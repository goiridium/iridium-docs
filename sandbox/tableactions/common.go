package tableactions

// invoices is the table every example in this package starts from: the
// regions show the actions added to it.
func invoices() *InvoiceTable {
	return Table(getDriver()).
		Columns(
			TextColumn("Name"),
			BadgeColumn("Status"),
			TextColumn("Amount"),
		)
}
