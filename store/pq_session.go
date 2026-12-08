// Copyright (c) 2026 Rajeh Taher
//
// Licensed under the MIT License. See LICENSE-MIT for details.

package store

import "context"

type pqSessionContextKey struct{}

// WithPQSession selects the PQXDH pairwise ratchet of a device. Signal
// identities, prekeys and sender keys remain shared with the classic scope.
func WithPQSession(ctx context.Context) context.Context {
	return context.WithValue(ctx, pqSessionContextKey{}, true)
}

// IsPQSession reports whether ctx selects the post-quantum pairwise scope.
func IsPQSession(ctx context.Context) bool {
	scoped, _ := ctx.Value(pqSessionContextKey{}).(bool)
	return scoped
}

// SignalSessionAddress returns the storage key in the selected pairwise scope.
func SignalSessionAddress(ctx context.Context, address string) string {
	if IsPQSession(ctx) {
		return PQSessionAddress(address)
	}
	return address
}

// PQSessionAddress returns the storage key of the post-quantum session for address.
// The suffix keeps the user prefix so existing migrations and bulk deletes work.
func PQSessionAddress(address string) string {
	return address + "_pq"
}
