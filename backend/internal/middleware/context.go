package middleware

import (
	"context"
)

type contextKey string

const CustomerIDKey contextKey = "customer_id"

func ContextWithCustomerID(ctx context.Context, customerID string) context.Context {
	return context.WithValue(ctx, CustomerIDKey, customerID)
}

func CustomerIDFromContext(ctx context.Context) (string, bool) {
	v := ctx.Value(CustomerIDKey)
	if v == nil {
		return "", false
	}
	id, ok := v.(string)
	return id, ok
}
