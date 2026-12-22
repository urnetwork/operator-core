package operator

import (
	"context"
	"time"
)

// What the compute ledger asks about deleted and held networks, read on the transaction doing the work. A host's DbTx
// may implement it; the ledger refuses to create or prune accounts on one that does not.
type ComputeRetentionTx interface {
	// The networks of the page whose rows may be pruned, each with whether it is deleted. One under a legal hold is absent.
	ComputePrunableNetworks(ctx context.Context, networkIds []Id, now time.Time) (map[Id]bool, error)
	// Whether the network has a deletion record. A network that is only missing has none.
	ComputeNetworkDeleted(ctx context.Context, networkId Id) (bool, error)
}
