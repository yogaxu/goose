package dialect

// TxSupporter is an optional interface that a [Querier] may implement to declare whether the
// database supports transaction operations.
//
// Queriers that do not implement this interface are assumed to support transactions.
type TxSupporter interface {
	SupportsTx() bool
}
