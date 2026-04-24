package alfred

// ReadClient is the subset of the alfred client API that consumers
// which only retrieve gossipped records (not publish them) depend on.
// Exposing it here lets the mesh topology snapshotter and other
// read-only consumers depend on a narrow interface instead of the full
// *Client, which in turn makes injecting fakes in tests trivial.
//
// *Client satisfies this interface.
type ReadClient interface {
	Request(dataType uint8) ([]Record, error)
}

// WriteClient is the subset used by gossip publishers — the management
// workers that call Set on a cadence. Kept symmetrical with ReadClient.
// *Client satisfies this interface.
type WriteClient interface {
	Set(dataType uint8, version uint8, payload []byte) error
}

// ReadWriteClient is the union consumers can use when they both publish
// and retrieve (e.g. the existing NodeDataWorker / GatewayWorker).
// *Client satisfies this interface.
type ReadWriteClient interface {
	ReadClient
	WriteClient
}
