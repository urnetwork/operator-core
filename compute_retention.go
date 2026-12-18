// Transaction-scoped decisions for the compute ledger. The host owns deletion and preservation records and
// discloses neither case details nor the contents of a hold to the extension.
package operator

import (
	"context"
	"time"
)

// An optional capability of a DbTx. The ledger must have an answer before pruning or creating an account.
// Both reads use the caller's transaction and its snapshot.
type ComputeRetentionTx interface {
	// Only the requested networks free to prune at now. A present key's value says whether the network
	// has a permanent deletion record. An absent key permits no pruning, including ordinary day rows.
	ComputePrunableNetworks(ctx context.Context, networkIds []Id, now time.Time) (map[Id]bool, error)
	// Whether a network's permanent deletion record bars opening a new account, even after the final prune.
	ComputeNetworkDeleted(ctx context.Context, networkId Id) (bool, error)
}
