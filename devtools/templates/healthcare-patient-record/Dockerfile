# Chaincode Docker image for {{.ProjectName}}
# Build: docker build -t sovereign-baas/chaincode-{{.ProjectName}} .
FROM golang:1.22-alpine AS builder

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o chaincode .

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /build/chaincode .
CMD ["./chaincode"]
