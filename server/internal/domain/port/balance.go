package port

// BalanceBook tracks tenant prepaid balance in micro units.
// Nil / disabled implementations treat all tenants as unlimited.
type BalanceBook interface {
	Enabled() bool
	HasCredit(tenantID string) bool
	Debit(tenantID string, micro int64)
	Get(tenantID string) (balanceMicro int64, currency string, ok bool)
}
