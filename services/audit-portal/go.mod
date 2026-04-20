module github.com/sovereign-baas-kernel/services/audit-portal

go 1.22

require github.com/lib/pq v1.10.9

replace (
	github.com/sovereign-baas-kernel/gen/go => ../../gen/go
	github.com/sovereign-baas-kernel/shared/go => ../../shared/go
)
