"""Sealed additive migration sets for the migrated production host.

This module is installed separately by the operator. Release archives cannot
change these hashes or authorize arbitrary SQL. Ordinary upgrades remain strict.
"""
import hashlib
import re
from pathlib import Path

VERSION = 'v1.3.26'
SEALED = {
    '257_add_usage_logs_api_key_cost_index_notx.sql': '94f124c3e50405f7b75746885111a4f662c331985a697de46fe946a17ff1f7d9',
    '258_mcp_oauth.sql': '751a1dcee6108afcecbd580b6e3140cca3480853fecd2174861b02f3a71e54a1',
    '259_openai_cache_write_ttl.sql': '532551ce7aee86b2ee0a78d397d422424ceed4051e31d5f542277c80c21b8b98',
    '260_group_force_openai_ultrafast.sql': 'd78e605d4fc2038c57f620dff398022823a850ea8994b129b50774ac49e20af1',
    '261_group_usage_rollup_nonblocking_build.sql': '5b6e9b57f9b354a96c6870185c034db8adc7def944efcddf654e39cd97770718',
    '262_channel_pricing_ultrafast_multiplier.sql': '458752b3523254ee60ab4a821261ab64df9216a6f208c1960e7b816f8c7cfd1d',
}


RETENTION_RELEASES = ('v1.3.43', 'v1.3.44')
RETENTION_SQL = {'263_media_artifact_delivery.sql': '129a587cc1415eaa10bddebeebb46d80264addf172ea0b18be68bf2e573aaa1f'}


LOGIN_FIREWALL_SEALED = {
    '264_login_protection.sql': 'ac928f678c44056a2453668b622341406ffc4345dfde6830da5be20e099dde44',
}

OLLAMA_RELEASE = 'v1.3.67'
GPTIMAGE_RELEASE = 'v1.3.69'
GPTIMAGE_SQL = {'266_gptimageweb_compatibility.sql': 'd1b865635c19cb3534dd4a9f74a1b50c609abcc5ab9cd4253ad67a5a66fecae8'}
OLLAMA_SQL = {'265_ollama_cloud_channel_monitor_provider.sql': 'a93cec8b10e5ef88f350fdfa5acd5f92ef3f6457078c82654e8b83c645c01cdc'}


BILLING_RELEASE = 'v1.3.76'
IMAGE_8K_RELEASE = 'v1.5.1'
IMAGE_8K_SQL = {'268_group_image_price_8k.sql': '374502b6fb23349053fa71cb9ee73f51c6ea3f9d1544df1344cf5e374398579c'}
IMAGE_8K_DUPLICATE_RELEASE = 'v1.5.3'
IMAGE_8K_DUPLICATE_SQL = {'253_group_image_price_8k.sql': '374502b6fb23349053fa71cb9ee73f51c6ea3f9d1544df1344cf5e374398579c'}
BUSINESS_ACCESS_RELEASE = 'v1.5.14'
MEDIA_DOWNLOAD_RELEASE = 'v1.5.17'
MEDIA_DOWNLOAD_SQL = {
    '271_media_artifact_download_tracking.sql': '4d5da2eeda75ae4b5d1162f6ca0702db01c5c54ecc85af839d8cdc332dc0e6a1',
}
IP_ALLOWLIST_RELEASE = 'v1.5.18'
IP_ALLOWLIST_SQL = {
    '272_login_ip_allowlist_manual_sync.sql': '0abce3cab1343c74e02616546efcc4df2f5433d90062465aeba5b59a3fa15f7b',
}
IMAGE_8K_USAGE_RELEASE = 'v1.5.23'
IMAGE_8K_USAGE_SQL = {
    '273_allow_8k_image_usage.sql': 'fe1d0049c6207d3bfe7f58f125105f71020979dc757bf7fa45a33c8875a6fec7',
}
OPS_ALERT_SILENCES_SQL = {
    '255_recreate_ops_alert_silences.sql': 'e92f244ced97af590d110f01e118431499dec6e1e0fc8334991b21fb64b2d6c7',
}
IMAGE_8K_USAGE_REVIEWED_SQL = {**OPS_ALERT_SILENCES_SQL, **IP_ALLOWLIST_SQL, **IMAGE_8K_USAGE_SQL}
LOGIN_ALLOWLIST_FIX_RELEASE = 'v1.5.24'
LOGIN_ALLOWLIST_FIX_SQL = {
    '274_login_allowlist_permissions_and_firewall_ack.sql': '771c7f5714568dfebaf38e0a80a2ade855c915b1f171dfd914525c281b178dfa',
}
LOGIN_ALLOWLIST_FIX_REVIEWED_SQL = {**IMAGE_8K_USAGE_REVIEWED_SQL, **LOGIN_ALLOWLIST_FIX_SQL}
BUSINESS_ACCESS_SQL = {
    '269_add_group_user_concurrency_limit.sql': 'cd4dec9f10d0f28938c3b98197f22bf6a3299df1fa169d739bef86886502d633',
    '270_add_business_roles.sql': 'dbec96e4a5bf22792dd5492011b2e9d9e1819da73b4b21211c4901f00223a1a6',
}
BILLING_SQL = {'267_service_billing.sql': '76b645151e1b0784c3d7a46510bd9b059719abdb3aeea52c9de7644deb2664f0'}
BILLING_TABLES = ('billing_services', 'billing_products', 'billing_price_versions', 'billing_authorizations', 'billing_grants', 'billing_orders', 'billing_price_snapshots', 'billing_usage_events', 'billing_transactions', 'billing_receivables', 'billing_anomalies', 'billing_operations')


def reviewed_login_firewall_release():
    # Installed independently of release archives by the gateway operator.
    path = Path(__file__).with_name('login-firewall-release')
    try:
        stat = path.stat()
    except FileNotFoundError:
        return None
    if path.is_symlink() or stat.st_uid != 0 or stat.st_mode & 0o022:
        raise ValueError('login firewall release receipt is not root-controlled')
    version = path.read_text(encoding='ascii').strip()
    if not re.fullmatch(r'v[0-9]+\.[0-9]+\.[0-9]+', version) or version == VERSION:
        raise ValueError('invalid reviewed login firewall release version')
    return version


def validate(version, before, target, folder):
    if before == target:
        return []
    if version == VERSION:
        inventory = SEALED
    elif version in RETENTION_RELEASES:
        inventory = RETENTION_SQL
    elif version == OLLAMA_RELEASE:
        inventory = OLLAMA_SQL
    elif version == BILLING_RELEASE:
        inventory = BILLING_SQL
    elif version == IMAGE_8K_RELEASE:
        inventory = IMAGE_8K_SQL
    elif version == IMAGE_8K_DUPLICATE_RELEASE:
        inventory = IMAGE_8K_DUPLICATE_SQL
    elif version == GPTIMAGE_RELEASE:
        inventory = GPTIMAGE_SQL
    elif version == BUSINESS_ACCESS_RELEASE:
        inventory = BUSINESS_ACCESS_SQL
    elif version == MEDIA_DOWNLOAD_RELEASE:
        inventory = MEDIA_DOWNLOAD_SQL
    elif version == IP_ALLOWLIST_RELEASE:
        inventory = IP_ALLOWLIST_SQL
    elif version == IMAGE_8K_USAGE_RELEASE:
        # v1.5.17 is the last published production release. It predates the
        # allowlist migration, so a direct v1.5.23 upgrade may need both 272
        # and 273. If 272 is already present, only 273 is returned below.
        inventory = IMAGE_8K_USAGE_REVIEWED_SQL
    elif version == LOGIN_ALLOWLIST_FIX_RELEASE:
        inventory = LOGIN_ALLOWLIST_FIX_REVIEWED_SQL
    elif version and version == reviewed_login_firewall_release():
        inventory = LOGIN_FIREWALL_SEALED
    else:
        raise ValueError('new migrations require an explicitly reviewed release')
    missing = set(target) - set(before)
    if not missing or not missing <= inventory.keys():
        raise ValueError('outside sealed migration inventory')
    if any(target.get(k) != v for k, v in before.items()):
        raise ValueError('historical migrations changed or disappeared')
    if any(target.get(k) != v for k, v in inventory.items()):
        raise ValueError('release differs from sealed migration checksums')
    files = []
    for name, digest in inventory.items():
        sql = (folder / name).read_text(encoding='utf8').replace('\r\n', '\n').strip()
        if hashlib.sha256(sql.encode()).hexdigest() != digest:
            raise ValueError('sealed SQL source checksum mismatch')
        if name in missing:
            files.append((name, digest, sql))
    return files


def apply(files, execute, query, app_role):
    """Execute with a host administrator; query returns one scalar string."""
    if not re.fullmatch('[a-z_][a-z0-9_]*', app_role):
        raise ValueError('invalid application role')
    for name, digest, sql in files:
        if (SEALED | RETENTION_SQL | LOGIN_FIREWALL_SEALED | OLLAMA_SQL | GPTIMAGE_SQL | BILLING_SQL | IMAGE_8K_SQL | IMAGE_8K_DUPLICATE_SQL | BUSINESS_ACCESS_SQL | MEDIA_DOWNLOAD_SQL | IP_ALLOWLIST_SQL | IMAGE_8K_USAGE_SQL | LOGIN_ALLOWLIST_FIX_SQL | OPS_ALERT_SILENCES_SQL).get(name) != digest or hashlib.sha256(sql.encode()).hexdigest() != digest:
            raise ValueError('unsealed migration')
        record = f"INSERT INTO schema_migrations(filename,checksum) VALUES('{name}','{digest}');"
        if name.endswith('_notx.sql'):
            # Concurrent index DDL cannot share a transaction with its receipt.
            # Inspect invalid remnants before IF NOT EXISTS can hide a failure.
            name_index = 'idx_usage_logs_api_key_created_cost'
            state = query("SELECT coalesce((SELECT indisvalid::text FROM pg_index WHERE indexrelid=to_regclass('public." + name_index + "')),'missing');")
            if state in ('false', 'f'):
                execute('SET lock_timeout=\'5s\'; SET statement_timeout=\'30min\';', 'DROP INDEX CONCURRENTLY IF EXISTS ' + name_index + ';')
            execute("SET lock_timeout='5s'; SET statement_timeout='30min';", sql)
            if query("SELECT indisvalid::text FROM pg_index WHERE indexrelid=to_regclass('public." + name_index + "');") not in ('true', 't'):
                raise ValueError('concurrent index is not valid')
            execute('', record)
        else:
            ownership = ''
            if name == '258_mcp_oauth.sql':
                ownership = '\n'.join(f'ALTER TABLE {table} OWNER TO "{app_role}";' for table in ('mcp_oauth_grants', 'mcp_oauth_codes', 'mcp_oauth_credentials'))
            if name == '264_login_protection.sql':
                ownership = f'ALTER TABLE login_ip_bans OWNER TO "{app_role}";'
            if name in OPS_ALERT_SILENCES_SQL:
                ownership = f'ALTER TABLE ops_alert_silences OWNER TO "{app_role}";'
            if name in LOGIN_ALLOWLIST_FIX_SQL:
                ownership = '\n'.join((
                    f'GRANT SELECT, INSERT, DELETE ON TABLE login_ip_allowlist TO "{app_role}";',
                    f'GRANT USAGE ON SEQUENCE login_ip_allowlist_id_seq TO "{app_role}";',
                ))
            if name in BILLING_SQL:
                ownership = '\n'.join(f'ALTER TABLE {table} OWNER TO "{app_role}";' for table in BILLING_TABLES)
                ownership += f'\nALTER FUNCTION billing_apply_credit() OWNER TO "{app_role}";'
            if name in GPTIMAGE_SQL:
                ownership = '\n'.join(f'ALTER TABLE {table} OWNER TO "{app_role}";' for table in ('gptimage_groups', 'gptimage_keys', 'gptimage_accounts', 'gptimage_tasks'))
            execute('', "BEGIN; SET LOCAL lock_timeout='3s'; SET LOCAL statement_timeout='60s';\n" + sql + '\n' + ownership + '\n' + record + '\nCOMMIT;')
