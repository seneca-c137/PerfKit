collect_api() {
  local url=$1
  local count=${2:-1}
  local interval=${3:-0}
  local state_dir="${XDG_STATE_HOME:-$HOME/.local/state}/perfkit"
  local run_dir curl_exit=0 attempt curl_file error_file sample_file

  if [[ ! -d "$state_dir/runs" ]]; then
    echo "Run ./bin/perfkit init first." >&2
    return 1
  fi

  run_dir=$(mktemp -d "$state_dir/runs/run-XXXXXXXX")
  mkdir -p "$run_dir/raw"
  : > "$run_dir/samples.ndjson"

  for (( attempt = 1; attempt <= count; attempt++ )); do
    curl_exit=0
    curl_file="$run_dir/raw/curl-$attempt.json"
    error_file="$run_dir/raw/error-$attempt.txt"
    sample_file="$run_dir/raw/sample-$attempt.json"

    curl -q --silent --show-error --globoff \
      --proto '=http,https' --max-time 10 \
      --output /dev/null \
      --write-out '%{json}\n' \
      -- "$url" > "$curl_file" 2> "$error_file" || curl_exit=$?

    if [[ ! -s "$curl_file" ]]; then
      printf '{}\n' > "$curl_file"
    fi

    jq -e \
      --arg url "$url" \
      --argjson attempt "$attempt" \
      --arg measured_at "$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
      --argjson code "$curl_exit" \
      --rawfile error "$error_file" '
      {
        attempt: $attempt,
        measured_at: $measured_at,
        url: $url,
        curl_exit: $code,
        error: ($error | rtrimstr("\n")),
        outcome: (
          if $code != 0 then "Transport failure"
          elif .http_code >= 400 then "HTTP error"
          elif .http_code >= 300 then "Redirect"
          else "Success"
          end
        ),
        status: (if .http_code == 0 then null else .http_code end),
        remote_ip: (.remote_ip // null),
        http_version: (.http_version // null),
        redirects: (.num_redirects // 0),
        download_bytes: (.size_download // 0),
        download_speed_bytes_per_sec: (.speed_download // 0),
        dns_ms: (if .time_namelookup > 0 then .time_namelookup * 1000 else null end),
        connect_ms: (if .time_connect > 0 then .time_connect * 1000 else null end),
        tcp_ms: (
          if .time_connect > 0 and .time_namelookup > 0
          then (.time_connect - .time_namelookup) * 1000
          elif .time_connect > 0
          then .time_connect * 1000
          else null
          end
        ),
        tls_ms: (
          if .time_appconnect > 0 and .time_connect > 0
          then (.time_appconnect - .time_connect) * 1000
          else null
          end
        ),
        request_ms: (
          if .time_pretransfer > 0 and .time_appconnect > 0
          then (.time_pretransfer - .time_appconnect) * 1000
          elif .time_pretransfer > 0 and .time_connect > 0
          then (.time_pretransfer - .time_connect) * 1000
          else null
          end
        ),
        first_byte_ms: (if .time_starttransfer > 0 then .time_starttransfer * 1000 else null end),
        server_ms: (
          if .time_starttransfer > 0 and .time_pretransfer > 0
          then (.time_starttransfer - .time_pretransfer) * 1000
          else null
          end
        ),
        download_ms: (
          if .time_total > 0 and .time_starttransfer > 0
          then (.time_total - .time_starttransfer) * 1000
          else null
          end
        ),
        total_ms: (.time_total * 1000)
      }
    ' "$curl_file" > "$sample_file"
    cat "$sample_file" >> "$run_dir/samples.ndjson"

    if (( attempt < count )); then
      sleep "$interval"
    fi
  done

  jq -s '
    def values($field):
      [.[] | .[$field] | select(. != null)];
    def percentile($items; $p):
      if ($items | length) == 0 then null
      else
        ($items | sort) as $sorted |
        ([((($sorted | length) * $p) | ceil) - 1, 0] | max) as $index |
        $sorted[$index]
      end;
    def statistic($field):
      (values($field)) as $items |
      {
        samples: ($items | length),
        min_ms: (if ($items | length) > 0 then ($items | min) else null end),
        average_ms: (if ($items | length) > 0 then (($items | add) / ($items | length)) else null end),
        p50_ms: percentile($items; 0.50),
        p95_ms: percentile($items; 0.95),
        p99_ms: percentile($items; 0.99),
        max_ms: (if ($items | length) > 0 then ($items | max) else null end)
      };
    . as $samples |
    {
      schema_version: 1,
      url: ($samples[0].url // null),
      sample_count: ($samples | length),
      successful_samples: ([$samples[] | select(.outcome == "Success")] | length),
      failed_samples: ([$samples[] | select(.outcome != "Success")] | length),
      statistics: {
        total_ms: statistic("total_ms"),
        first_byte_ms: statistic("first_byte_ms"),
        server_ms: statistic("server_ms"),
        download_ms: statistic("download_ms")
      },
      samples: $samples
    }
  ' "$run_dir/samples.ndjson" > "$run_dir/result.json"

  # Publish only after result.json is complete.
  ln -s "$run_dir" "$run_dir/publish"
  mv -Tf -- "$run_dir/publish" "$state_dir/latest"

  jq -r -f "$project_dir/reports/terminal.jq" "$run_dir/result.json"
}
