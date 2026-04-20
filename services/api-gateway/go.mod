module github.com/sovereign-baas-kernel/services/api-gateway

go 1.25.0

require (
	github.com/go-chi/chi/v5 v5.2.5
	github.com/golang-jwt/jwt/v5 v5.3.1
	github.com/lib/pq v1.12.3
	github.com/sovereign-baas-kernel/gen/go v0.0.0
	github.com/sovereign-baas-kernel/shared/go v0.0.0-00010101000000-000000000000
	google.golang.org/grpc v1.64.0
	google.golang.org/protobuf v1.36.8
)

require (
	github.com/google/uuid v1.6.0 // indirect
	golang.org/x/net v0.22.0 // indirect
	golang.org/x/sys v0.35.0 // indirect
	golang.org/x/text v0.14.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20240318140521-94a12d6c2237 // indirect
)

replace (
	github.com/sovereign-baas-kernel/gen/go => ../../gen/go
	github.com/sovereign-baas-kernel/shared/go => ../../shared/go
)
