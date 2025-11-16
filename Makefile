PROTO_FILES := proto/link/link.proto
GEN_DIR := ./gen/go

PROTOC ?= protoc
PROTOC_VERSION_EXPECTED := 25

PROTOC_GEN_GO ?= protoc-gen-go
PROTOC_GEN_GO_GRPC ?= protoc-gen-go-grpc


# Start All
start-all: kafka-down kafka-up start-write-to-db-service start-api-gateway-service

#Start api_gateway_service
start-api-gateway-service:
	cd api_gateway_service && go run cmd/main.go

#Start MicroServices
start-write-to-db-service:
	cd write_to_db_service && go run cmd/main.go

# Swagger

swagger:
	@echo Starting swagger generating
	swag init -g */*/*.go

# Kafka

kafka-up:
	@echo Starting kafka
	docker compose -f kafka/docker-compose.yml up -d --build

kafka-down:
	@echo Disable kafka
	docker compose -f kafka/docker-compose.yml down -v


# Protobuf

proto_kafka:
	@echo Generating kafka proto
	cd proto/kafka && protoc --go_out=. --go-grpc_opt=require_unimplemented_servers=false --go-grpc_out=. kafka.proto

proto_write_to_db_service:
	@echo Generating product reader microservice proto
	cd write_to_db_service/proto/write_to_db_reader && protoc --go_out=. --go-grpc_opt=require_unimplemented_servers=false --go-grpc_out=. write_to_db.proto
proto_write_to_db_messages_service:
	@echo Generating product reader microservice proto
	cd write_to_db_service/proto/write_to_db_reader && protoc --go_out=. --go-grpc_opt=require_unimplemented_servers=false --go-grpc_out=. write_to_db_messages.proto
