# OpenTelemetry Collector Profiles

Use `otel/opentelemetry-collector-contrib` image.

The app SDK should always send OTLP to collector.  
Backend choice is controlled by which config file you run.

## Profiles

- `collector-datadog.yaml`: send traces/metrics/logs to Datadog
- `collector-elk.yaml`: send traces/metrics/logs to Elasticsearch (ELK)
- `collector-grafana.yaml`: send traces to Tempo, logs to Loki, metrics to Mimir/remote-write
- `collector-multi.yaml`: send to all destinations in parallel

## Example Run (Datadog)

```bash
docker run --rm -p 4317:4317 -p 4318:4318 \
  -e DD_API_KEY=your_api_key \
  -e DD_SITE=datadoghq.com \
  -v "$(pwd)/deploy/collector/collector-datadog.yaml:/etc/otelcol-contrib/config.yaml" \
  otel/opentelemetry-collector-contrib:latest
```

## Example Run (ELK)

```bash
docker run --rm -p 4317:4317 -p 4318:4318 \
  -e ELASTIC_ENDPOINT=http://elasticsearch:9200 \
  -e ELASTIC_USER=elastic \
  -e ELASTIC_PASSWORD=changeme \
  -v "$(pwd)/deploy/collector/collector-elk.yaml:/etc/otelcol-contrib/config.yaml" \
  otel/opentelemetry-collector-contrib:latest
```

