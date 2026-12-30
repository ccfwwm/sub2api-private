// login-firewall applies Sub2API's persisted login bans to the origin host.
package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"log"
	"net/netip"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/loginprotection"
	"github.com/lib/pq"
)

const (
	eventBatchSize = 128
	eventBatchWait = 250 * time.Millisecond
)

func main() {
	geo := flag.String("nginx-geo", "/var/lib/sub2api-login-firewall/banned.geo", "path included by the Sub2API Nginx geo block")
	flag.Parse()
	dsn := os.Getenv("SUB2API_LOGIN_FIREWALL_DSN")
	if dsn == "" {
		log.Fatal("SUB2API_LOGIN_FIREWALL_DSN is required")
	}
	policy, err := loginprotection.NewAddressPolicy(strings.Split(os.Getenv(loginprotection.ExcludedNetworksEnv), ","))
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	edge, err := openHostPolicy(*geo, policy)
	if err != nil {
		log.Fatal(err)
	}
	if err := edge.restore(ctx); err != nil {
		log.Fatal(err)
	}
	dialer := &postgresDialer{container: os.Getenv("SUB2API_LOGIN_POSTGRES_CONTAINER"), network: os.Getenv("SUB2API_LOGIN_POSTGRES_NETWORK")}
	if (dialer.container == "") != (dialer.network == "") {
		log.Fatal("set both PostgreSQL container and network or neither")
	}
	connector, err := pq.NewConnector(dsn)
	if err != nil {
		log.Fatal("invalid PostgreSQL connection settings")
	}
	connector.Dialer(dialer)
	db := sql.OpenDB(connector)
	defer func() { _ = db.Close() }()
	db.SetMaxOpenConns(2)
	if dialer.container != "" {
		// Retire idle connections before the next recovery pass so it can
		// discover a replacement container even if the old socket is stale.
		db.SetConnMaxIdleTime(20 * time.Second)
	}
	store := loginprotection.NewStore(db)
	listener := pq.NewDialListener(dialer, dsn, time.Second, 20*time.Second, func(event pq.ListenerEventType, err error) {
		if err != nil {
			log.Printf("PostgreSQL firewall notification connection unavailable (event %d), check container network and database access", event)
		} else {
			log.Print("PostgreSQL firewall notification connection ready")
		}
	})
	defer func() { _ = listener.Close() }()
	// Listen before draining the outstanding index. A commit during startup
	// is either visible to the drain or arrives through this subscription.
	listenDone := make(chan error, 1)
	go func() { listenDone <- listener.Listen(loginprotection.NotifyChannel) }()
	select {
	case <-ctx.Done():
		return
	case <-time.After(5 * time.Second):
		// Listen can block indefinitely. Its goroutine keeps trying while
		// the independent SQL connection recovers pending changes.
		log.Print("still waiting for notifications, starting periodic recovery")
	case err := <-listenDone:
		if err != nil {
			log.Fatal("could not subscribe to login firewall events")
		}
	}
	if err := run(ctx, store, edge, listener.Notify); err != nil && !errors.Is(err, context.Canceled) {
		log.Fatal(err)
	}
}

func run(ctx context.Context, store *loginprotection.Store, edge *hostPolicy, notices <-chan *pq.Notification) error {
	recheck := time.NewTicker(30 * time.Second)
	defer recheck.Stop()
	recoverOutstanding := true
	for {
		if recoverOutstanding {
			if err := recoverBans(ctx, store, edge); err != nil {
				log.Print("could not complete login firewall recovery, retrying outstanding changes")
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(3 * time.Second):
					continue
				}
			}
		}

		var first *pq.Notification
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-recheck.C:
			recoverOutstanding = true
			continue
		case event, ok := <-notices:
			if !ok {
				return errors.New("login firewall notification channel closed")
			}
			first = event
		}
		if first == nil {
			recoverOutstanding = true
			continue
		}
		ips, reconnect := collectEvents(ctx, first.Extra, notices)
		recoverOutstanding = reconnect
		if err := applyEvents(ctx, store, edge, ips); err != nil {
			log.Print("could not consume login firewall events, recovering outstanding changes")
			recoverOutstanding = true
		}
	}
}

func collectEvents(ctx context.Context, first string, notices <-chan *pq.Notification) (map[string]struct{}, bool) {
	ips := map[string]struct{}{first: {}}
	timer := time.NewTimer(eventBatchWait)
	defer timer.Stop()
	reconnect := false
	for count := 1; count < eventBatchSize; count++ {
		select {
		case <-ctx.Done():
			return ips, reconnect
		case <-timer.C:
			return ips, reconnect
		case event, ok := <-notices:
			if !ok {
				return ips, reconnect
			}
			if event == nil {
				reconnect = true
			} else {
				ips[event.Extra] = struct{}{}
			}
		}
	}
	return ips, reconnect
}

func applyEvents(ctx context.Context, store *loginprotection.Store, edge *hostPolicy, ips map[string]struct{}) error {
	bans := make([]loginprotection.Ban, 0, len(ips))
	for ip := range ips {
		addr, err := netip.ParseAddr(ip)
		if err != nil || addr.Zone() != "" {
			continue
		}
		readCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		ban, err := store.BanByIP(readCtx, addr.Unmap().String())
		cancel()
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		if ban.SyncRequested && (ban.FirewallStatus != "applied" || ban.NginxStatus != "applied") {
			bans = append(bans, ban)
		}
	}
	return applyBans(ctx, store, edge, bans)
}

func recoverBans(ctx context.Context, store *loginprotection.Store, edge *hostPolicy) error {
	after := ""
	for {
		readCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		bans, err := store.OutstandingAfter(readCtx, after, eventBatchSize)
		cancel()
		if err != nil {
			return err
		}
		if err := applyBans(ctx, store, edge, bans); err != nil {
			return err
		}
		if len(bans) < eventBatchSize {
			return nil
		}
		after = bans[len(bans)-1].IP
	}
}

func applyBans(ctx context.Context, store *loginprotection.Store, edge *hostPolicy, bans []loginprotection.Ban) error {
	if len(bans) == 0 {
		return nil
	}
	result := edge.apply(ctx, bans)
	for i, ban := range bans {
		writeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		err := store.Acknowledge(writeCtx, ban, result[i].firewall, result[i].nginx)
		cancel()
		if err != nil {
			return err
		}
	}
	return nil
}
