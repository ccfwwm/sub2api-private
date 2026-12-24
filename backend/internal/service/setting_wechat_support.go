package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"image/png"
	"strconv"
	"strings"
	"unicode/utf8"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

// These settings must never be included in public settings or HTML injection.
const (
	supportEnabled = "wechat_support_enabled"
	supportID      = "wechat_support_id"
	supportQR      = "wechat_support_qr"
)

type WeChatSupport struct {
	Enabled  bool   `json:"enabled"`
	WeChatID string `json:"wechat_id"`
	QRCode   string `json:"qr_code"`
}

func (s *SettingService) WeChatSupportEnabled(ctx context.Context) (bool, error) {
	values, err := s.settingRepo.GetMultiple(ctx, []string{supportEnabled})
	return values[supportEnabled] == "true", err
}

func (s *SettingService) GetWeChatSupport(ctx context.Context) (WeChatSupport, error) {
	values, err := s.settingRepo.GetMultiple(ctx, []string{supportEnabled, supportID, supportQR})
	if err != nil {
		return WeChatSupport{}, err
	}
	id, qr := values[supportID], values[supportQR]
	return WeChatSupport{Enabled: values[supportEnabled] == "true" && id != "" && qr != "", WeChatID: id, QRCode: qr}, nil
}

func validSupportQR(data string) bool {
	const maxBytes = 300 * 1024
	encoded, ok := strings.CutPrefix(data, "data:image/png;base64,")
	if !ok || len(encoded) > base64.StdEncoding.EncodedLen(maxBytes) {
		return false
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(raw) > maxBytes {
		return false
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil || cfg.Width > 2048 || cfg.Height > 2048 {
		return false
	}
	_, err = png.Decode(bytes.NewReader(raw))
	return err == nil
}

func (s *SettingService) SaveWeChatSupport(ctx context.Context, input WeChatSupport) error {
	id := strings.TrimSpace(input.WeChatID)
	if (input.Enabled && (id == "" || input.QRCode == "")) || utf8.RuneCountInString(id) > 64 || strings.ContainsAny(id, "\r\n\t") {
		return infraerrors.BadRequest("INVALID_SUPPORT_CONTACT", "Provide a WeChat ID and QR code before enabling support")
	}
	if input.QRCode != "" && !validSupportQR(input.QRCode) {
		return infraerrors.BadRequest("INVALID_SUPPORT_QR", "Upload a PNG up to 300 KiB and 2048 pixels per side")
	}
	return s.settingRepo.SetMultiple(ctx, map[string]string{
		supportEnabled: strconv.FormatBool(input.Enabled), supportID: id, supportQR: input.QRCode,
	})
}
