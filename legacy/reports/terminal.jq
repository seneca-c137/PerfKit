def ms:
  if . == null then "unavailable"
  else "\((. * 1000 | round) / 1000) ms"
  end;

def phase(name; value):
  if value == null then empty
  else {name: name, value: value}
  end;

def phases:
  [
    phase("DNS lookup"; .dns_ms),
    phase("TCP connection"; .tcp_ms),
    phase("TLS handshake"; .tls_ms),
    phase("Request preparation"; .request_ms),
    phase("Server response"; .server_ms),
    phase("Response download"; .download_ms)
  ];

def largest_phase:
  phases | max_by(.value);

def advice:
  if . == "DNS lookup" then "Check DNS resolver latency or hostname resolution."
  elif . == "TCP connection" then "Check network distance, routing, or server availability."
  elif . == "TLS handshake" then "Check TLS negotiation, certificate chain, or connection reuse."
  elif . == "Request preparation" then "Check client-side request setup or proxy negotiation."
  elif . == "Server response" then "The server spent most of the time before sending the first byte; inspect server work, database calls, or upstream services."
  else "The response body took most of the time to download; check payload size, bandwidth, compression, or streaming."
  end;

def single_report:
"GET \(.url)",
"Outcome             \(.outcome)",
"HTTP status         \(.status // "unavailable")",
"Remote IP           \(.remote_ip // "unavailable")",
"HTTP version        \(.http_version // "unavailable")",
"Redirects           \(.redirects)",
"",
"Timing breakdown",
"DNS lookup          \(.dns_ms | ms)",
"TCP connection      \(.tcp_ms | ms)",
"TLS handshake       \(.tls_ms | ms)",
"Request preparation \(.request_ms | ms)",
"Time to first byte  \(.first_byte_ms | ms)",
"Server response     \(.server_ms | ms)",
"Response download   \(.download_ms | ms)",
"Total time          \(.total_ms | ms)",
(if .total_ms != null and .total_ms > 0 then
  (largest_phase as $phase |
    "",
    "Largest contributor",
    "\($phase.name) (\($phase.value | ms), \((($phase.value / .total_ms) * 100 | round))% of total)",
    ($phase.name | advice)
  )
 else empty end),
(if .download_bytes != null then
  "Download            \(.download_bytes) bytes (\(.download_speed_bytes_per_sec | round) bytes/s)"
 else empty end),
(if .curl_exit != 0 then "curl error          \(.error)" else empty end)
;

def stat_line($label; $stat):
  "\($label) \($stat.min_ms | ms) \($stat.average_ms | ms) \($stat.p50_ms | ms) \($stat.p95_ms | ms) \($stat.p99_ms | ms) \($stat.max_ms | ms)";

def average_phase($field; $name):
  {name: $name, value: ([.samples[] | .[$field] | select(. != null)] | if length > 0 then add / length else null end)};

def aggregate_report:
  . as $run |
  "GET \($run.url)",
  "Samples             \($run.sample_count)",
  "Successful          \($run.successful_samples)",
  "Failed              \($run.failed_samples)",
  "",
  "Latency statistics",
  "                    min       avg       p50       p95       p99       max",
  stat_line("Total time         "; $run.statistics.total_ms),
  stat_line("Time to first byte "; $run.statistics.first_byte_ms),
  stat_line("Server response    "; $run.statistics.server_ms),
  stat_line("Response download  "; $run.statistics.download_ms),
  ([$run | average_phase("dns_ms"; "DNS lookup"),
             average_phase("tcp_ms"; "TCP connection"),
             average_phase("tls_ms"; "TLS handshake"),
             average_phase("server_ms"; "Server response"),
             average_phase("download_ms"; "Response download")]
   | map(select(.value != null))
   | if length > 0 then max_by(.value) else null end) as $phase |
  (if $phase != null then
    "",
    "Largest average contributor",
    "\($phase.name) (\($phase.value | ms))",
    ($phase.name | advice)
   else empty end);

if ((.samples? // null) | type) == "array" then aggregate_report else single_report end
