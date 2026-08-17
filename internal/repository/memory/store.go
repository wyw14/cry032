package memory

import app "github.com/wyw14/cry032/internal/application/dispatch"

// Keep the adapter contract explicit at compile time. The ledger
// implementation is split into ledger.go and seed.go so state transitions and
// demo fixtures can evolve independently.
var _ app.Store = (*Store)(nil)
