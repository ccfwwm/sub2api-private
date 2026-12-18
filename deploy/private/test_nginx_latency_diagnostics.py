import unittest

from nginx_latency_diagnostics import (
    ALT_SVC,
    FIELDS,
    add_latency_fields,
    enable_http3,
    enable_http3_docs,
    enable_tls_resumption,
)


class NginxLatencyDiagnosticsTest(unittest.TestCase):
    def setUp(self):
        self.original = (
            "log_format sub2api_perf escape=json\n"
            "    '{\"protocol\":\"$server_protocol\",\"request_seconds\":$request_time}';\n"
        )

    def test_adds_tls_and_connection_fields_idempotently(self):
        updated = add_latency_fields(self.original)

        for field in FIELDS:
            self.assertIn(field, updated)
        self.assertEqual(add_latency_fields(updated), updated)

    def test_rejects_a_partial_update(self):
        partial = self.original.replace(
            '"protocol":"$server_protocol",',
            '"protocol":"$server_protocol","tls_protocol":"$ssl_protocol",',
        )

        with self.assertRaisesRegex(ValueError, "partially installed"):
            add_latency_fields(partial)

    def test_rejects_unrecognized_log_format(self):
        with self.assertRaisesRegex(ValueError, "expected one"):
            add_latency_fields("log_format other '$request_time';\n")

    def test_enables_tls_resumption_only_for_the_dedicated_vhost(self):
        original = (
            "server {\n    server_name code.aicodeme.xyz;\n"
            "    ssl_session_cache shared:sub2api_ssl:20m;\n"
            "    ssl_session_timeout 1d;\n"
            "    ssl_session_tickets off;\n}\n"
        )

        updated = enable_tls_resumption(original)
        self.assertIn("ssl_session_tickets on;", updated)
        self.assertIn("ssl_early_data off;", updated)
        self.assertEqual(enable_tls_resumption(updated), updated)
        with self.assertRaisesRegex(ValueError, "dedicated"):
            enable_tls_resumption(original.replace("code.aicodeme.xyz", "example.org"))

    def test_enables_http3_and_advertises_it_on_api_locations(self):
        original = (
            "server {\n"
            "    listen 443 ssl http2;\n"
            "    listen [::]:443 ssl http2;\n"
            "    server_name code.aicodeme.xyz;\n"
            "    ssl_early_data off;\n"
            "    location ^~ /v1/ {\n"
            "        add_header X-Accel-Buffering no always;\n"
            "    }\n"
            "    location ^~ /api/ {\n"
            "        add_header X-Accel-Buffering no always;\n"
            "    }\n"
            "    location = /responses {\n"
            "        add_header X-Accel-Buffering no always;\n"
            "    }\n"
            "}\n"
        )

        updated = enable_http3(original)

        self.assertIn("listen 443 quic reuseport;", updated)
        self.assertIn("listen [::]:443 quic reuseport;", updated)
        self.assertEqual(updated.count(ALT_SVC), 4)
        self.assertEqual(enable_http3(updated), updated)

    def test_adds_http3_header_to_docs_location(self):
        original = (
            "location ^~ /docs/ {\n"
            "    add_header Content-Security-Policy \"frame-ancestors 'self'\" always;\n"
            "}\n"
        )
        updated = enable_http3_docs(original)
        self.assertIn(ALT_SVC, updated)
        self.assertEqual(enable_http3_docs(updated), updated)


if __name__ == "__main__":
    unittest.main()
