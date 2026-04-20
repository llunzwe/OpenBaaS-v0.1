package http

import (
	"encoding/json"
	"io"
	"net/http"
	"time"

	commonv1 "github.com/sovereign-baas-kernel/gen/go/common/v1"
	gatewayv1 "github.com/sovereign-baas-kernel/gen/go/control/gateway/v1"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/durationpb"
)

var protoJSONMarshalOpts = protojson.MarshalOptions{
	UseProtoNames:   true,
	EmitUnpopulated: false,
}

var protoJSONUnmarshalOpts = protojson.UnmarshalOptions{
	DiscardUnknown: true,
}

// BuildSubmitTransactionRequest constructs a SubmitTransactionRequest from an HTTP request.
func BuildSubmitTransactionRequest(r *http.Request, reqCtx *commonv1.RequestContext, tenant, channel, chaincode, function string) (*gatewayv1.SubmitTransactionRequest, error) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()

	args := parseArgs(body)

	return &gatewayv1.SubmitTransactionRequest{
		Context:     reqCtx,
		ChannelId:   channel,
		ChaincodeId: chaincode,
		Function:    function,
		Args:        args,
	}, nil
}

// BuildEvaluateTransactionRequest constructs a GatewayEvaluateTransactionRequest from an HTTP request.
func BuildEvaluateTransactionRequest(r *http.Request, reqCtx *commonv1.RequestContext, tenant, channel, chaincode, function string) (*gatewayv1.GatewayEvaluateTransactionRequest, error) {
	var args [][]byte

	// Prefer query parameter ?args=["a","b"]
	argsParam := r.URL.Query().Get("args")
	if argsParam != "" {
		var arr []json.RawMessage
		if err := json.Unmarshal([]byte(argsParam), &arr); err == nil {
			args = make([][]byte, len(arr))
			for i, v := range arr {
				args[i] = []byte(v)
			}
		}
	}

	// Fallback to body if no query args
	if len(args) == 0 {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		defer r.Body.Close()
		args = parseArgs(body)
	}

	timeout := 30 * time.Second
	return &gatewayv1.GatewayEvaluateTransactionRequest{
		Context:     reqCtx,
		ChannelId:   channel,
		ChaincodeId: chaincode,
		Function:    function,
		Args:        args,
		Timeout:     durationpb.New(timeout),
	}, nil
}

// BuildGetTransactionStatusRequest constructs a GetTransactionStatusRequest from URL params.
func BuildGetTransactionStatusRequest(reqCtx *commonv1.RequestContext, channel, txID string) *gatewayv1.GetTransactionStatusRequest {
	return &gatewayv1.GetTransactionStatusRequest{
		Context:       reqCtx,
		ChannelId:     channel,
		TransactionId: txID,
	}
}

// parseArgs attempts to parse a JSON body as an array of arguments.
// If the body is empty, it returns nil.
// If the body is a JSON array, each element becomes an argument.
// Otherwise, the entire body becomes a single argument.
func parseArgs(body []byte) [][]byte {
	if len(body) == 0 {
		return nil
	}
	var arr []json.RawMessage
	if err := json.Unmarshal(body, &arr); err == nil {
		args := make([][]byte, len(arr))
		for i, v := range arr {
			args[i] = []byte(v)
		}
		return args
	}
	return [][]byte{body}
}

// WriteProtoJSON writes a protobuf message as JSON with the correct Content-Type.
func WriteProtoJSON(w http.ResponseWriter, status int, msg proto.Message) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	b, err := protoJSONMarshalOpts.Marshal(msg)
	if err != nil {
		return err
	}
	_, err = w.Write(b)
	return err
}

// WriteJSON writes an arbitrary JSON-encodable value with the correct Content-Type.
func WriteJSON(w http.ResponseWriter, status int, v interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(v)
}

// WriteError writes a structured JSON error response.
func WriteError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	resp := map[string]interface{}{
		"errors": []map[string]interface{}{
			{
				"code":      code,
				"message":   message,
				"status":    status,
				"retryable": status >= 500,
			},
		},
		"request_id": "",
	}
	_ = json.NewEncoder(w).Encode(resp)
}

// WriteProtoError writes a commonv1.ErrorResponse as JSON and maps gRPC-style codes to HTTP status.
func WriteProtoError(w http.ResponseWriter, errResp *commonv1.ErrorResponse) {
	status := http.StatusInternalServerError
	if len(errResp.Errors) > 0 {
		switch errResp.Errors[0].Code {
		case commonv1.PlatformErrorCode_UNAUTHENTICATED:
			status = http.StatusUnauthorized
		case commonv1.PlatformErrorCode_PERMISSION_DENIED,
			commonv1.PlatformErrorCode_INSUFFICIENT_PRIVILEGES:
			status = http.StatusForbidden
		case commonv1.PlatformErrorCode_TENANT_NOT_FOUND,
			commonv1.PlatformErrorCode_CHANNEL_NOT_FOUND,
			commonv1.PlatformErrorCode_CHAINCODE_NOT_FOUND:
			status = http.StatusNotFound
		case commonv1.PlatformErrorCode_INVALID_CHANNEL,
			commonv1.PlatformErrorCode_TOKEN_INVALID,
			commonv1.PlatformErrorCode_CSR_INVALID:
			status = http.StatusBadRequest
		case commonv1.PlatformErrorCode_TIMEOUT,
			commonv1.PlatformErrorCode_ORACLE_INJECTION_TIMEOUT,
			commonv1.PlatformErrorCode_ORDERER_TIMEOUT:
			status = http.StatusGatewayTimeout
		case commonv1.PlatformErrorCode_RATE_LIMIT_EXCEEDED,
			commonv1.PlatformErrorCode_RATE_LIMIT_EXCEEDED_POLICY:
			status = http.StatusTooManyRequests
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	b, _ := protoJSONMarshalOpts.Marshal(errResp)
	_, _ = w.Write(b)
}
