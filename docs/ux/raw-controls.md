# Raw controls known list

Hand-made controls and OS checks in `app/screens/*.tsx`, counted by
`go test -run TestRawControls ./...` (`app/raw_controls_test.go`).
The kit in `app/ui/` replaces them (docs/ux/kit.md, CONTRIBUTING.md).

The guard fails when a count goes up, a new file has any, or a count
goes down and this list was not lowered. The list only shrinks.

| File | role="button" | raw input | OS checks |
|---|---:|---:|---:|
| app/screens/AppearanceSettingsTab.tsx | 2 | 0 | 0 |
| app/screens/CountersSettingsTab.tsx | 5 | 1 | 0 |
| app/screens/DataSettingsTab.tsx | 25 | 11 | 0 |
| app/screens/DiscountsSettingsTab.tsx | 1 | 2 | 0 |
| app/screens/LoyaltySettingsTab.tsx | 2 | 1 | 0 |
| app/screens/MobileAccessSettingsTab.tsx | 1 | 0 | 0 |
| app/screens/OrderFlowSettingsTab.tsx | 1 | 5 | 0 |
| app/screens/PaymentMethodsSection.tsx | 8 | 2 | 0 |
| app/screens/PrivacySettingsTab.tsx | 1 | 0 | 0 |
| app/screens/QrMenuSettingsTab.tsx | 4 | 0 | 0 |
| app/screens/ServerAppSettingsTab.tsx | 2 | 0 | 0 |
| app/screens/Settings.tsx | 3 | 6 | 0 |
| app/screens/StationsSection.tsx | 0 | 1 | 0 |
| app/screens/TaxSection.tsx | 12 | 3 | 0 |
| app/screens/UpdatesSettingsTab.tsx | 1 | 0 | 0 |
| app/screens/WhatsAppSection.tsx | 6 | 0 | 0 |
