# Raw controls known list

Hand-made controls and OS checks in `app/screens/*.tsx`, counted by
`go test -run TestRawControls ./...` (`app/raw_controls_test.go`).
The kit in `app/ui/` replaces them (docs/ux/kit.md, CONTRIBUTING.md).

The guard fails when a count goes up, a new file has any, or a count
goes down and this list was not lowered. The list only shrinks.

| File | role="button" | raw input | OS checks |
|---|---:|---:|---:|
| app/screens/AppearanceSettingsTab.tsx | 2 | 0 | 0 |
| app/screens/CountersSettingsTab.tsx | 7 | 1 | 0 |
| app/screens/DataSettingsTab.tsx | 28 | 11 | 0 |
| app/screens/DiscountsSettingsTab.tsx | 2 | 2 | 0 |
| app/screens/Expenses.tsx | 17 | 11 | 0 |
| app/screens/Inventory.tsx | 14 | 8 | 0 |
| app/screens/LoyaltySettingsTab.tsx | 3 | 1 | 0 |
| app/screens/MobileAccessSettingsTab.tsx | 2 | 0 | 0 |
| app/screens/OrderFlowSettingsTab.tsx | 5 | 5 | 0 |
| app/screens/PaymentMethodsSection.tsx | 8 | 2 | 0 |
| app/screens/PosWorkflowSettingsTab.tsx | 2 | 0 | 0 |
| app/screens/PrivacySettingsTab.tsx | 2 | 0 | 0 |
| app/screens/QrMenuSettingsTab.tsx | 4 | 0 | 0 |
| app/screens/RecipeSection.tsx | 4 | 1 | 0 |
| app/screens/ServerAppSettingsTab.tsx | 5 | 0 | 0 |
| app/screens/Settings.tsx | 10 | 6 | 0 |
| app/screens/Split.tsx | 17 | 1 | 0 |
| app/screens/StationsSection.tsx | 9 | 1 | 0 |
| app/screens/TaxSection.tsx | 14 | 3 | 0 |
| app/screens/UpdatesSettingsTab.tsx | 3 | 0 | 0 |
| app/screens/WhatsAppSection.tsx | 8 | 0 | 0 |
