package settings

import "app/perm"

func GetAs(actorID string) (Settings, error) {
	if _, err := perm.Require(actorID, "settings.view"); err != nil {
		return Settings{}, err
	}
	return Get()
}

func SaveAs(actorID string, s Settings) (Settings, error) {
	if _, err := perm.Require(actorID, "settings.manage"); err != nil {
		return Settings{}, err
	}
	return Save(s)
}

func ListPrintersAs(actorID string) ([]string, error) {
	if _, err := perm.Require(actorID, "settings.view"); err != nil {
		return nil, err
	}
	return ListPrinters()
}

func ProfilesAs(actorID string) []ProfileOption {
	if _, err := perm.Require(actorID, "settings.view"); err != nil {
		return []ProfileOption{}
	}
	return ProfileOptions()
}

func PrinterStatusAs(actorID string) (Status, error) {
	if _, err := perm.Require(actorID, "printers.manage"); err != nil {
		return Status{}, err
	}
	return PrinterStatus()
}

func TestPrintAs(actorID string) error {
	if _, err := perm.Require(actorID, "printers.manage"); err != nil {
		return err
	}
	return TestPrint()
}

func TicketPreviewAs(actorID string) (Preview, error) {
	if _, err := perm.Require(actorID, "settings.view"); err != nil {
		return Preview{}, err
	}
	return TicketPreview()
}

func KotPreviewAs(actorID string) (Preview, error) {
	if _, err := perm.Require(actorID, "printers.manage"); err != nil {
		return Preview{}, err
	}
	return KotPreview()
}

func GetKOTLanguageAs(actorID string) (string, error) {
	if _, err := perm.Require(actorID, "settings.view"); err != nil {
		return "", err
	}
	return KOTLanguage()
}

func SaveKOTLanguageAs(actorID, lang string) (string, error) {
	if _, err := perm.Require(actorID, "settings.manage"); err != nil {
		return "", err
	}
	return SetKOTLanguage(lang)
}

func KOTLanguageOptionsAs(actorID string) []KOTLanguageOption {
	if _, err := perm.Require(actorID, "settings.view"); err != nil {
		return []KOTLanguageOption{}
	}
	return KOTLanguageOptions()
}

func GetTaxConfigAs(actorID string) (TaxConfig, error) {
	if _, err := perm.Require(actorID, "settings.view"); err != nil {
		return TaxConfig{}, err
	}
	return GetTaxConfig()
}

func SaveTaxConfigAs(actorID string, cfg TaxConfig) (TaxConfig, error) {
	if _, err := perm.Require(actorID, "settings.manage"); err != nil {
		return TaxConfig{}, err
	}
	return SaveTaxConfig(cfg, actorID)
}
