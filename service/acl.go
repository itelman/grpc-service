package service

import (
	"context"
	"encoding/json"
	"strings"

	"google.golang.org/grpc/metadata"
)

// aclRules maps a consumer name to the list of full gRPC method names it may
// call. A rule can name a method exactly ("/main.Biz/Check") or grant an
// entire service with a trailing wildcard ("/main.Biz/*").
type aclRules map[string][]string

func parseACL(data string) (aclRules, error) {
	rules := aclRules{}
	if err := json.Unmarshal([]byte(data), &rules); err != nil {
		return nil, err
	}
	return rules, nil
}

// allowed reports whether consumer is permitted to call fullMethod.
func (a aclRules) allowed(consumer, fullMethod string) bool {
	for _, rule := range a[consumer] {
		if rule == fullMethod {
			return true
		}
		if strings.HasSuffix(rule, "/*") {
			prefix := strings.TrimSuffix(rule, "*")
			if strings.HasPrefix(fullMethod, prefix) {
				return true
			}
		}
	}
	return false
}

// consumerFromContext extracts the "consumer" metadata field the client is
// expected to send on every call.
func consumerFromContext(ctx context.Context) (string, bool) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", false
	}
	values := md.Get("consumer")
	if len(values) == 0 {
		return "", false
	}
	return values[0], true
}
