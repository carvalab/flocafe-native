// The one list of gallery screens: the UX gates and screenshots
// (app/zz-gallery.test.tsx, app/a11y.test.tsx, app/uxtree_test.go) and the A2
// matrix (app/gallery_seed.go) read it. TestGalleryScreenListMatchesBranches
// keeps it equal to the Screen branches in app/zz-gallery.tsx.
package main

type galleryScreen struct {
	Name       string
	Top        int  // 1..n: full-window task screen, A2 matrix order; 0: other screen
	MatrixOnly bool // extra matrix state of a top screen; not a UX gate screen
}

var galleryScreenList = []galleryScreen{
	{Name: "AccountSettingsTab"}, {Name: "AppearanceSettingsTab"},
	{Name: "Cash", Top: 9}, {Name: "CountersSettingsTab"},
	{Name: "Customers"}, {Name: "Dashboard"},
	{Name: "DataSettingsTab"}, {Name: "DiscountsSettingsTab"},
	{Name: "Expenses"}, {Name: "Inventory"},
	{Name: "KitchenCore", Top: 4}, {Name: "Kitchen"},
	{Name: "Login"}, {Name: "LoyaltySettingsTab"},
	{Name: "MobileAccessSettingsTab"}, {Name: "OrderFlowSettingsTab"},
	{Name: "Orders", Top: 7}, {Name: "OrderDetail", Top: 8, MatrixOnly: true},
	{Name: "PaymentMethodsSection"}, {Name: "PosCartLine"},
	{Name: "PosCustomerPicker"}, {Name: "PosDiscountFields"},
	{Name: "PosDiscountSheet"}, {Name: "PosPaid"},
	{Name: "PosTablePicker"}, {Name: "Pos", Top: 1},
	{Name: "PosPay", Top: 2, MatrixOnly: true}, {Name: "PosWorkflowSettingsTab"},
	{Name: "PrivacySettingsTab"}, {Name: "ProductOptionsSheet"},
	{Name: "Products"}, {Name: "QrMenuSettingsTab"},
	{Name: "RecipeSection"}, {Name: "Role"},
	{Name: "ServerAppSettingsTab"}, {Name: "Settings"},
	{Name: "Split", Top: 3}, {Name: "Staff"},
	{Name: "StationsSection"}, {Name: "Tables", Top: 6},
	{Name: "TaxSection"}, {Name: "UpdatesSettingsTab"},
	{Name: "Waiter", Top: 5}, {Name: "WhatsAppSection"},
}

// galleryScreens are the UX gate and screenshot screens.
func galleryScreens() []string {
	var out []string
	for _, s := range galleryScreenList {
		if !s.MatrixOnly {
			out = append(out, s.Name)
		}
	}
	return out
}

// galleryTopScreens are the full-window task screens in A2 matrix order.
func galleryTopScreens() []string {
	byRank := make([]string, len(galleryScreenList)+1)
	for _, s := range galleryScreenList {
		if s.Top > 0 {
			byRank[s.Top] = s.Name
		}
	}
	var out []string
	for _, name := range byRank[1:] {
		if name != "" {
			out = append(out, name)
		}
	}
	return out
}

// galleryOtherScreens are the rest of the matrix screens, in list order.
func galleryOtherScreens() []string {
	var out []string
	for _, s := range galleryScreenList {
		if !s.MatrixOnly && s.Top == 0 {
			out = append(out, s.Name)
		}
	}
	return out
}
