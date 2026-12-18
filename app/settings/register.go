package settings

import "app/internal/fn"

func init() {
	fn.Register("app/settings", map[string]any{
		"getSettings":           fn.Actor(GetAs),
		"saveSettings":          fn.Actor(SaveAs),
		"listPrinters":          fn.Actor(ListPrintersAs),
		"listProfiles":          fn.Actor(ProfilesAs),
		"printerStatus":         fn.Actor(PrinterStatusAs),
		"testPrint":             fn.Actor(TestPrintAs),
		"ticketPreview":         fn.Actor(TicketPreviewAs),
		"kotPreview":            fn.Actor(KotPreviewAs),
		"getKOTLanguage":        fn.Actor(GetKOTLanguageAs),
		"saveKOTLanguage":       fn.Actor(SaveKOTLanguageAs),
		"listKOTLanguages":      fn.Actor(KOTLanguageOptionsAs),
		"splitChecksEnabled":    fn.Actor(SplitChecksEnabledAs),
		"setSplitChecksEnabled": fn.Actor(SetSplitChecksEnabledAs),
		"getAppearance":         fn.Actor(GetAppearanceAs),
		"saveAppearance":        fn.Actor(SaveAppearanceAs),
		"getOrderFlow":          fn.Actor(GetOrderFlowAs),
		"saveOrderFlow":         fn.Actor(SaveOrderFlowAs),
		"getPosWorkflow":        fn.Actor(GetPosWorkflowAs),
		"savePosWorkflow":       fn.Actor(SavePosWorkflowAs),
		"getDiscounts":          fn.Actor(GetDiscountsAs),
		"saveDiscounts":         fn.Actor(SaveDiscountsAs),
		"getPrivacy":            fn.Actor(GetPrivacyAs),
		"savePrivacy":           fn.Actor(SavePrivacyAs),
		"getLoyalty":            fn.Actor(GetLoyaltyAs),
		"saveLoyalty":           fn.Actor(SaveLoyaltyAs),
		"globalRateCandidates":  fn.Actor(GlobalRateCandidatesAs),
		"applyGlobalRate":       fn.Actor(ApplyGlobalRateAs),
		"getCounters":           fn.Actor(GetCountersAs),
		"setMultiCounter":       fn.Actor(SetMultiCounterAs),
		"saveCounter":           fn.Actor(SaveCounterAs),
		"deleteCounter":         fn.Actor(DeleteCounterAs),
		"getTaxConfig":          fn.Actor(GetTaxConfigAs),
		"saveTaxConfig":         fn.Actor(SaveTaxConfigAs),
	})
}
