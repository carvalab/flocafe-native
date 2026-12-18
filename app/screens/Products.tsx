import { Scroll, signal, Text, View } from "nsgo";
import { Select } from "nsgo/ui";
import { deleteCategory, deleteProduct, listCatalog, saveCategory, saveProduct } from "app/catalog";
import { deleteRecipe, getRecipe, listSupplies, saveRecipe } from "app/inventory";
import { RecipeSection } from "./RecipeSection";
import { money, refreshMoneyFormat } from "../ui/money";
import { plural } from "../ui/plural";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";
import { look } from "../ui/look";
import { Button } from "../ui/Button";
import { Chip } from "../ui/Chip";
import { Field } from "../ui/Field";
import { ListRow } from "../ui/ListRow";
import { PageHeader } from "../ui/PageHeader";

const taxBehaviors = [
  { value: "country_default", label: "Country default" },
  { value: "inclusive", label: "Tax included" },
  { value: "exclusive", label: "Tax added" },
  { value: "exempt", label: "Exempt" },
];

const pill = look.chip.off + " min-h-0 px-2.5 py-0.5 text-xs " + look.text.secondary;

export function Products() {
  refreshMoneyFormat();
  const data = signal<any>({ categories: [], products: [], taxCategories: [] });
  const selectedCategoryID = signal("");
  const mode = signal<"list" | "category" | "product">("list");
  const error = signal("");
  const status = signal("");

  // Category edit sheet
  const cID = signal("");
  const cName = signal("");
  const cActive = signal(true);
  const cSort = signal(0);
  const deleteOpen = signal(false);
  const reassignTo = signal("");
  const categoryProductCount = () => products().filter((p: any) => p.categoryID === cID()).length;
  const reassignOptions = () => categories().filter((c: any) => c.id !== cID()).map((c: any) => ({ value: c.id, label: c.name }));

  // Product edit sheet
  const pID = signal("");
  const pName = signal("");
  const pPrice = signal("");
  const pDesc = signal("");
  const pCategory = signal("");
  const pSKU = signal("");
  const pTaxCategory = signal("");
  const pTaxBehavior = signal("country_default");
  const pActive = signal(true);
  const pSort = signal(0);
  const pVariants = signal<any[]>([]);
  const advanced = signal(false);

  // Product recipe (ingredients taken from supply stock on sale)
  const recipeItems = signal<any[]>([]);
  const recipeExists = signal(false);
  const supplies = signal<any[]>([]);
  const loadSupplies = () => {
    supplies.set(listSupplies(currentUserID(), { includeInactive: false, search: "", lowStockOnly: false }) || []);
  };
  const loadRecipe = (productID: string) => {
    recipeExists.set(false);
    recipeItems.set([]);
    if (productID === "") return;
    const recipe = getRecipe(currentUserID(), productID);
    if (!recipe) return;
    recipeExists.set(true);
    recipeItems.set(
      (recipe.items || []).map((it: any, i: number) => ({
        key: "r" + i,
        supplyID: it.supplyID,
        quantity: String(it.quantity ?? ""),
        unit: it.unit || it.baseUnit,
      })),
    );
  };
  const submitRecipe = () => {
    try {
      error.set("");
      status.set("");
      if (pID() === "") {
        throw new Error("Save the product first, then add its recipe");
      }
      const items = recipeItems().map((it: any) => {
        const quantity = Number(it.quantity);
        if (it.quantity.trim() === "" || Number.isNaN(quantity)) {
          throw new Error("item.quantity must be a finite number");
        }
        return { supplyID: it.supplyID, quantity, unit: it.unit };
      });
      saveRecipe(currentUserID(), { productID: pID(), items });
      loadRecipe(pID());
      status.set("Recipe saved");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };
  const removeRecipe = () => {
    try {
      error.set("");
      status.set("");
      deleteRecipe(currentUserID(), pID());
      loadRecipe(pID());
      status.set("Recipe removed");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const load = () => {
    try {
      data.set(listCatalog(currentUserID()));
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  try {
    load();
  } catch (e: any) {
    error.set(errorText(e));
  }

  const categories = () => data().categories || [];
  const products = () => data().products || [];
  const productsFor = () =>
    selectedCategoryID() === ""
      ? products()
      : products().filter((p: any) => p.categoryID === selectedCategoryID());
  const selectedCategory = () => categories().find((c: any) => c.id === selectedCategoryID());

  const categoryOptions = () => [
    { value: "", label: "Uncategorized" },
    ...categories().map((c: any) => ({ value: c.id, label: c.name })),
  ];
  const taxOptions = () => [
    { value: "", label: "Country default" },
    ...(data().taxCategories || []).map((c: any) => ({ value: c.id, label: c.label })),
  ];

  const startNewCategory = () => {
    error.set("");
    status.set("");
    cID.set("");
    cName.set("");
    cActive.set(true);
    cSort.set(0);
    deleteOpen.set(false);
    mode.set("category");
  };

  const startEditCategory = () => {
    const c = selectedCategory();
    if (!c) return;
    error.set("");
    status.set("");
    cID.set(c.id);
    cName.set(c.name);
    cActive.set(c.active);
    cSort.set(c.sortOrder ?? 0);
    deleteOpen.set(false);
    mode.set("category");
  };

  const submitCategory = () => {
    try {
      error.set("");
      status.set("");
      const saved = saveCategory(currentUserID(), {
        id: cID(),
        name: cName(),
        description: "",
        sortOrder: cSort(),
        active: cActive(),
      });
      load();
      selectedCategoryID.set(saved.id || "");
      mode.set("list");
      status.set("Saved");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const deleteCategoryNow = (action: string, target: string) => {
    try {
      error.set("");
      status.set("");
      deleteCategory(currentUserID(), cID(), action, target);
      load();
      selectedCategoryID.set("");
      deleteOpen.set(false);
      mode.set("list");
      status.set("Deleted");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const removeCategory = () => {
    if (categoryProductCount() === 0) {
      deleteCategoryNow("", "");
      return;
    }
    const options = reassignOptions();
    reassignTo.set(options.length > 0 ? options[0].value : "");
    deleteOpen.set(true);
  };

  const startNewProduct = () => {
    error.set("");
    status.set("");
    pID.set("");
    pName.set("");
    pPrice.set("");
    pDesc.set("");
    pCategory.set(selectedCategoryID());
    pSKU.set("");
    pTaxCategory.set("");
    pTaxBehavior.set("country_default");
    pActive.set(true);
    pSort.set(0);
    pVariants.set([]);
    advanced.set(false);
    loadRecipe("");
    try {
      loadSupplies();
    } catch (e: any) {
      error.set(errorText(e));
    }
    mode.set("product");
  };

  const startEditProduct = (p: any) => {
    error.set("");
    status.set("");
    pID.set(p.id);
    pName.set(p.name || "");
    pPrice.set(String(p.price ?? ""));
    pDesc.set(p.description || "");
    pCategory.set(p.categoryID || "");
    pSKU.set(p.sku || "");
    pTaxCategory.set(p.taxCategoryID || "");
    pTaxBehavior.set(p.taxBehavior || "country_default");
    pActive.set(Boolean(p.active));
    pSort.set(p.sortOrder ?? 0);
    pVariants.set(
      (p.variants || []).map((v: any, i: number) => ({
        key: "v" + i + "-" + (v.id || ""),
        id: v.id || "",
        name: v.name || "",
        sku: v.sku || "",
        price: String(v.price ?? ""),
        sortOrder: v.sortOrder ?? i,
        active: true,
      })),
    );
    advanced.set(false);
    loadRecipe(p.id);
    try {
      loadSupplies();
    } catch (e: any) {
      error.set(errorText(e));
    }
    mode.set("product");
  };

  const addVariant = () => {
    const next = pVariants().slice();
    next.push({
      key: "v-" + String(Math.round(Math.random() * 1e9)),
      id: "",
      name: "",
      sku: "",
      price: "",
      sortOrder: next.length,
      active: true,
    });
    pVariants.set(next);
  };

  const updateVariant = (key: string, field: string, value: any) => {
    pVariants.set(pVariants().map((v: any) => (v.key === key ? { ...v, [field]: value } : v)));
  };

  const removeVariant = (key: string) => {
    pVariants.set(pVariants().filter((v: any) => v.key !== key));
  };

  const submitProduct = () => {
    try {
      error.set("");
      status.set("");
      const price = Number(pPrice());
      if (pPrice().trim() === "" || Number.isNaN(price)) {
        throw new Error("price must be a non-negative number");
      }
      const variants = pVariants().map((v: any, i: number) => ({
        id: v.id || "",
        name: v.name || "",
        sku: v.sku || "",
        price: Number(v.price || "0"),
        active: true,
        sortOrder: v.sortOrder ?? i,
      }));
      const saved = saveProduct(currentUserID(), {
        id: pID(),
        categoryID: pCategory(),
        name: pName(),
        description: pDesc(),
        price,
        sku: pSKU(),
        taxCategoryID: pTaxCategory(),
        taxBehavior: pTaxBehavior(),
        active: pActive(),
        sortOrder: pSort(),
        variants,
      });
      load();
      selectedCategoryID.set(saved.categoryID || "");
      mode.set("list");
      status.set("Saved");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  const removeProduct = () => {
    try {
      error.set("");
      status.set("");
      deleteProduct(currentUserID(), pID());
      load();
      mode.set("list");
      status.set("Deleted");
    } catch (e: any) {
      error.set(errorText(e));
    }
  };

  return (
    <View testID="products-screen" class="flex-1 gap-4">
      <PageHeader testID="products-title">Products</PageHeader>
      <If when={status() !== ""}>
        <Text testID="products-status" class={"text-sm " + look.text.secondary}>{status()}</Text>
      </If>

      <If when={error() !== ""}>
        <ErrorBanner testID="products-error" text={error()} />
      </If>

      <If when={mode() === "list"}>
        <View class="gap-2">
          <Text class={"text-sm font-medium " + look.text.secondary}>Categories</Text>
          <View class="flex-row flex-wrap items-center gap-2">
            <Chip
              testID="category-row-all"
              accessibilityLabel="All products"
              selected={selectedCategoryID() === ""}
              onPress={() => {
                selectedCategoryID.set("");
                mode.set("list");
                error.set("");
              }}
            >
              All products
            </Chip>
            <Each of={categories()} key={(c: any) => c.id}>
              {(c: any) => (
                <Chip
                  testID={"category-row-" + c().id}
                  accessibilityLabel={"Category " + c().name}
                  selected={selectedCategoryID() === c().id}
                  onPress={() => {
                    selectedCategoryID.set(c().id);
                    mode.set("list");
                    error.set("");
                  }}
                >
                  {c().name + (c().active ? "" : " · Hidden")}
                </Chip>
              )}
            </Each>
            <Button variant="secondary" testID="category-new" accessibilityLabel="New category" onPress={startNewCategory}>
              New category
            </Button>
          </View>
        </View>
        <View class="flex-row flex-wrap items-center justify-between gap-2">
          <Text class={"text-xl font-semibold " + look.text.primary}>
            {selectedCategory() ? selectedCategory().name : "All products"}
          </Text>
          <View class="flex-row flex-wrap items-center gap-2">
            <If when={selectedCategory() !== undefined}>
              <Button variant="link" testID="category-edit" accessibilityLabel="Edit category" onPress={startEditCategory}>
                Edit category
              </Button>
            </If>
            <Button variant="primary" testID="product-new" accessibilityLabel="New product" onPress={startNewProduct}>
              New product
            </Button>
          </View>
        </View>
        <Scroll class="flex-1">
          <View class="max-w-4xl gap-3 pr-1 pb-4">
            <If when={productsFor().length === 0}>
              <Text testID="products-empty" class={"text-base " + look.text.secondary}>
                No products here yet.
              </Text>
            </If>
            <If when={productsFor().length > 0}>
              <View class={"overflow-hidden " + look.card}>
                <Each of={productsFor()} key={(p: any) => p.id}>
                  {(p: any, i: any) => (
                    <View>
                      <If when={i() > 0}>
                        <View class={"mx-4 " + look.separator} />
                      </If>
                      <ListRow
                        testID={"product-row-" + p().id}
                        accessibilityLabel={"Edit " + p().name}
                        onPress={() => startEditProduct(p())}
                      >
                        <View class="flex-1 gap-1">
                          <View class="flex-row items-center justify-between gap-2">
                            <Text class={"flex-1 text-base font-medium " + look.text.primary}>{p().name}</Text>
                            <Text class={"text-base font-medium tabular-nums " + look.text.primary}>{money(p().price)}</Text>
                          </View>
                          <If when={Boolean(p().taxCategoryID)}>
                            <Text class={"text-sm " + look.text.secondary}>
                              {"Tax: " + p().taxCategoryID}
                            </Text>
                          </If>
                          <View class="flex-row flex-wrap items-center gap-2 pt-1">
                            <If when={!p().active}>
                              <Text class={pill}>Hidden</Text>
                            </If>
                            <If when={(p().variants || []).length > 0}>
                              <Text class={pill}>{p().variants.length === 1 ? "1 variant" : p().variants.length + " variants"}</Text>
                            </If>
                          </View>
                        </View>
                      </ListRow>
                    </View>
                  )}
                </Each>
              </View>
            </If>
          </View>
        </Scroll>
      </If>

      <If when={mode() === "category"}>
        <View class={"max-w-2xl gap-4 p-5 " + look.card}>
          <Text class={"text-xl font-semibold " + look.text.primary}>
            {cID() === "" ? "New category" : "Edit category"}
          </Text>
          <Field label="Name" testID="category-name" value={cName()} onChange={({ value }: any) => cName.set(value)} />
          <Chip
            testID="category-visible"
            accessibilityLabel="Toggle category visibility"
            selected={cActive()}
            onPress={() => cActive.set(!cActive())}
          >
            {cActive() ? "Visible in POS" : "Hidden from POS"}
          </Chip>
          <If when={deleteOpen()}>
            <View class={"gap-3 p-4 " + look.card}>
              <Text testID="category-delete-note" class={"text-sm " + look.text.secondary}>
                This category has {String(categoryProductCount())} {plural(Number(categoryProductCount()), "product", "products")}. Move them to another category or delete them too.
              </Text>
              <If when={reassignOptions().length > 0}>
                <View class="gap-1">
                  <Text class={"text-sm font-medium " + look.text.secondary}>Move products to</Text>
                  <Select
                    style={{ height: 44, fontSize: 16 } as any}
                    accessibilityLabel="Move products to"
                    testID="category-delete-target"
                    options={reassignOptions()}
                    value={reassignTo()}
                    onChange={({ value }: any) => reassignTo.set(value)}
                  />
                </View>
              </If>
              <View class="flex-row flex-wrap items-center gap-2">
                <If when={reassignOptions().length > 0}>
                  <Button
                    variant="primary"
                    testID="category-delete-reassign"
                    accessibilityLabel="Move products and delete"
                    onPress={() => deleteCategoryNow("reassign", reassignTo())}
                  >
                    Move products and delete
                  </Button>
                </If>
                <Button
                  variant="destructive"
                  testID="category-delete-all"
                  accessibilityLabel="Delete products too"
                  onPress={() => deleteCategoryNow("delete_all", "")}
                >
                  Delete products too
                </Button>
                <Button
                  variant="secondary"
                  testID="category-delete-cancel"
                  accessibilityLabel="Cancel delete"
                  onPress={() => deleteOpen.set(false)}
                >
                  Cancel delete
                </Button>
              </View>
            </View>
          </If>
          <If when={!deleteOpen()}>
            <View class="flex-row flex-wrap items-center gap-2 pt-2">
              <If when={cID() !== ""}>
                <Button variant="destructive" testID="category-delete" accessibilityLabel="Delete" onPress={removeCategory}>
                  Delete
                </Button>
              </If>
              <Button variant="secondary" testID="category-cancel" accessibilityLabel="Cancel" onPress={() => mode.set("list")}>
                Cancel
              </Button>
              <Button variant="primary" testID="category-save" accessibilityLabel="Save category" onPress={submitCategory}>
                Save category
              </Button>
            </View>
          </If>
        </View>
      </If>

      <If when={mode() === "product"}>
        <View class={"max-w-2xl flex-1 gap-4 p-5 " + look.card}>
          <Text class={"text-xl font-semibold " + look.text.primary}>
            {pID() === "" ? "New product" : "Edit product"}
          </Text>
          <Scroll class="flex-1">
            <View class="gap-3 pb-3 pr-1">
              <Field label="Name" testID="product-name" value={pName()} onChange={({ value }: any) => pName.set(value)} />
              <View class="w-48">
                <Field
                  label="Price"
                  testID="product-price"
                  value={pPrice()}
                  keyboardType="decimal-pad"
                  onChange={({ value }: any) => pPrice.set(value)}
                />
              </View>
              <View class="gap-1">
                <Text class={"text-sm font-medium " + look.text.secondary}>Category</Text>
                <Select
                  style={{ height: 44, fontSize: 16 } as any}
                  accessibilityLabel="Category"
                  testID="product-category"
                  options={categoryOptions()}
                  value={pCategory()}
                  onChange={({ value }: any) => pCategory.set(value)}
                />
              </View>
              <Field label="Description" testID="product-description" value={pDesc()} onChange={({ value }: any) => pDesc.set(value)} />
              <Chip
                testID="product-visible"
                accessibilityLabel="Toggle product availability"
                selected={pActive()}
                onPress={() => pActive.set(!pActive())}
              >
                {pActive() ? "Available in POS" : "Hidden from POS"}
              </Chip>

              <Button
                variant="link"
                testID="product-advanced"
                accessibilityLabel="Advanced product options"
                onPress={() => advanced.set(!advanced())}
              >
                {advanced() ? "Hide advanced" : "Advanced"}
              </Button>

              <If when={pID() !== ""}>
                <RecipeSection
                  items={recipeItems}
                  supplies={supplies}
                  onChange={(items: any[]) => recipeItems.set(items)}
                  onSave={submitRecipe}
                  onDelete={removeRecipe}
                  hasRecipe={recipeExists}
                />
              </If>

              <If when={advanced()}>
                <View class={"gap-3 p-4 " + look.card}>
                  <Field label="SKU" testID="product-sku" value={pSKU()} onChange={({ value }: any) => pSKU.set(value)} />
                  <View class="gap-1">
                    <Text class={"text-sm font-medium " + look.text.secondary}>Tax category override</Text>
                    <Select
                      style={{ height: 44, fontSize: 16 } as any}
                      accessibilityLabel="Tax category override"
                      testID="product-tax-category"
                      options={taxOptions()}
                      value={pTaxCategory()}
                      onChange={({ value }: any) => pTaxCategory.set(value)}
                    />
                  </View>
                  <View class="gap-1">
                    <Text class={"text-sm font-medium " + look.text.secondary}>Tax behavior</Text>
                    <Select
                      style={{ height: 44, fontSize: 16 } as any}
                      accessibilityLabel="Tax behavior"
                      testID="product-tax-behavior"
                      options={taxBehaviors}
                      value={pTaxBehavior()}
                      onChange={({ value }: any) => pTaxBehavior.set(value)}
                    />
                  </View>
                  <View class="gap-2">
                    <View class="flex-row items-center justify-between">
                      <Text class={"text-sm font-medium " + look.text.secondary}>Variants</Text>
                      <Button variant="secondary" testID="variant-add" accessibilityLabel="Add variant" onPress={addVariant}>
                        Add variant
                      </Button>
                    </View>
                    <Each of={pVariants()} key={(v: any) => v.key}>
                      {(v: any) => (
                        <View class={"gap-3 p-3 " + look.card}>
                          <Field
                            label="Variant name"
                            testID={"variant-name-" + v().key}
                            value={v().name}
                            onChange={({ value }: any) => updateVariant(v().key, "name", value)}
                          />
                          <View class="w-40">
                            <Field
                              label="Price"
                              testID={"variant-price-" + v().key}
                              value={v().price}
                              keyboardType="decimal-pad"
                              onChange={({ value }: any) => updateVariant(v().key, "price", value)}
                            />
                          </View>
                          <Button
                            variant="plain"
                            testID={"variant-remove-" + v().key}
                            accessibilityLabel="Remove variant"
                            onPress={() => removeVariant(v().key)}
                          >
                            <Text class={"text-base " + look.text.danger}>Remove variant</Text>
                          </Button>
                        </View>
                      )}
                    </Each>
                    <If when={pVariants().length === 0}>
                      <Text class={"text-base " + look.text.secondary}>One price for this product.</Text>
                    </If>
                  </View>
                </View>
              </If>
            </View>
          </Scroll>
          <View class="gap-3 pt-1">
            <View class={look.separator} />
            <View class="flex-row flex-wrap items-center gap-2">
              <If when={pID() !== ""}>
                <Button variant="destructive" testID="product-delete" accessibilityLabel="Delete" onPress={removeProduct}>
                  Delete
                </Button>
              </If>
              <Button variant="secondary" testID="product-cancel" accessibilityLabel="Cancel" onPress={() => mode.set("list")}>
                Cancel
              </Button>
              <Button variant="primary" testID="product-save" accessibilityLabel="Save product" onPress={submitProduct}>
                Save product
              </Button>
            </View>
          </View>
        </View>
      </If>
    </View>
  );
}
