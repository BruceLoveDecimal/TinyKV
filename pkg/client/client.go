// Package client provides the public SDK for interacting with CoreDB.
// In the current milestone the client talks directly to engine.DB.
// A future milestone will replace this with gRPC calls to a remote server.
package client

// Client is the high-level API for CoreDB.
type Client struct {
	// TODO: embed *engine.DB for local mode, or gRPC conn for remote mode
}

// Open returns a Client connected to the DB at the given path (local mode).
func Open(path string) (*Client, error) {
	panic("not implemented")
}

// Close closes the client and flushes all pending writes.
func (c *Client) Close() error {
	panic("not implemented")
}

// Get retrieves the value for key.
func (c *Client) Get(key []byte) ([]byte, error) {
	panic("not implemented")
}

// Put writes key→value.
func (c *Client) Put(key, value []byte) error {
	panic("not implemented")
}

// Delete removes key.
func (c *Client) Delete(key []byte) error {
	panic("not implemented")
}
