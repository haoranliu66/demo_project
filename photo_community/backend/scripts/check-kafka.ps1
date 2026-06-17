$ErrorActionPreference = "Continue"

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
$ZookeeperContainer = if (docker ps --format "{{.Names}}" | Select-String -Pattern "^photo-community-zookeeper$" -Quiet) {
  "photo-community-zookeeper"
} elseif (docker ps --format "{{.Names}}" | Select-String -Pattern "^zookeeper$" -Quiet) {
  "zookeeper"
} elseif (docker ps -a --format "{{.Names}}" | Select-String -Pattern "^photo-community-zookeeper$" -Quiet) {
  "photo-community-zookeeper"
} elseif (docker ps -a --format "{{.Names}}" | Select-String -Pattern "^zookeeper$" -Quiet) {
  "zookeeper"
} else {
  "photo-community-zookeeper"
}
$BootstrapServer = "kafka:29092"
$Topics = @("economy_events", "tracking_events")

Write-Host "== docker compose ps -a =="
docker compose ps -a

Write-Host ""
Write-Host "== kafka logs tail=100 =="
docker compose logs --tail=100 kafka

Write-Host ""
Write-Host "== zookeeper logs tail=100 =="
docker compose logs --tail=100 zookeeper

Write-Host ""
Write-Host "== host port check 127.0.0.1:8924 =="
Test-NetConnection 127.0.0.1 -Port 8924 | Select-Object ComputerName,RemoteAddress,RemotePort,TcpTestSucceeded

Write-Host ""
Write-Host "== kafka topic list before ensure =="
docker exec $KafkaContainer kafka-topics --bootstrap-server $BootstrapServer --list

foreach ($Topic in $Topics) {
  Write-Host ""
  Write-Host "== ensure topic: $Topic =="
  docker exec $KafkaContainer kafka-topics `
    --bootstrap-server $BootstrapServer `
    --create `
    --if-not-exists `
    --topic $Topic `
    --partitions 1 `
    --replication-factor 1
}

Write-Host ""
Write-Host "== kafka topic list after ensure =="
docker exec $KafkaContainer kafka-topics --bootstrap-server $BootstrapServer --list

Write-Host ""
Write-Host "Kafka diagnostic complete. Expected containers: $KafkaContainer, $ZookeeperContainer"
