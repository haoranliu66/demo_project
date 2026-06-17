$ErrorActionPreference = "Stop"

$KafkaContainer = if (docker ps --format "{{.Names}}" | Select-String -Pattern "^photo-community-kafka$" -Quiet) {
  "photo-community-kafka"
} elseif (docker ps --format "{{.Names}}" | Select-String -Pattern "^kafka$" -Quiet) {
  "kafka"
} elseif (docker ps -a --format "{{.Names}}" | Select-String -Pattern "^photo-community-kafka$" -Quiet) {
  "photo-community-kafka"
} elseif (docker ps -a --format "{{.Names}}" | Select-String -Pattern "^kafka$" -Quiet) {
  "kafka"
} else {
  "photo-community-kafka"
}
$BootstrapServer = "kafka:29092"
$Topics = @("economy_events", "tracking_events")

foreach ($Topic in $Topics) {
  Write-Host "Ensuring Kafka topic exists: $Topic"
  docker exec $KafkaContainer kafka-topics `
    --bootstrap-server $BootstrapServer `
    --create `
    --if-not-exists `
    --topic $Topic `
    --partitions 1 `
    --replication-factor 1
}

Write-Host "Kafka topics:"
docker exec $KafkaContainer kafka-topics --bootstrap-server $BootstrapServer --list
