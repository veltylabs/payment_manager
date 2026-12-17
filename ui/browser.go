package ui

import (
	paymentmanager "github.com/veltylabs/payment_manager"
	"webtyp.com/lang"
	"webtyp.com/model"
	"webtyp.com/view"
)

const descPayments lang.Text = "Payment records, reconciliation and refunds."

// Screens declara las pantallas que este módulo ofrece al menú de la app.
//
// Uso:
//
//	appScreens = append(appScreens, ui.Screens(d)...)
func Screens(d view.BrowserDeps) []view.Screen {
	return []view.Screen{
		{
			ID:          ID,
			Label:       NavLabel,
			Icon:        ID,
			Permission:  model.ResourceOf(&paymentmanager.PaymentModel),
			Help:        descPayments,
			PrimaryCard: NewPaymentsView(d.Caller, d.IDs),
		},
	}
}
