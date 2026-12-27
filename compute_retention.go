package operator

import (
	"context"
	"time"
)

// What the compute ledger asks about deleted and held networks: an optional capability of a DbTx. The ledger refuses to
// create or prune accounts on a transaction that does not have it. Both reads use the caller's transaction and its
// snapshot. The host owns the deletion and preservation records and discloses neither case details nor the contents of a
// hold.
type ComputeRetentionTx interface {
	// Only the requested networks free to prune at now. A present key's value says whether the network has a permanent
	// deletion record. An absent key (a legal hold, for one) permits no pruning, including ordinary day rows.
	ComputePrunableNetworks(ctx context.Context, networkIds []Id, now time.Time) (map[Id]bool, error)
	// Whether a network's permanent deletion record bars opening a new account, even after the final prune. A network that
	// is only missing has none.
	ComputeNetworkDeleted(ctx context.Context, networkId Id) (bool, error)
}
