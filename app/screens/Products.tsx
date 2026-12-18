import { Scroll, signal, Text, View } from "nsgo";
import { Input } from "nsgo/base";
import { Button, Select } from "nsgo/ui";
import { deleteCategory, deleteProduct, listCatalog, saveCategory, saveProduct } from "app/catalog";
import { deleteRecipe, getRecipe, listSupplies, saveRecipe } from "app/inventory";
import { RecipeSection } from "./RecipeSection";
import { money, refreshMoneyFormat } from "../ui/money";
import { plural } from "../ui/plural";
import { currentUserID } from "../ui/session";
import { ErrorBanner, errorText } from "../ui/ErrorBanner";

const taxBehaviors = [
  { value: "country_default", label: "Country default" },
  { value: "inclusive", label: "Tax included" },
  { value: "exclusive", label: "Tax added" },
  { value: "exempt", label: "Exempt" },
];

const link = "min-h-11 justify-center rounded-lg px-3 py-3 active:bg-zinc-100 dark:active:bg-zinc-800";
const chip = "rounded-full bg-zinc-100 px-3 py-1 text-sm text-zinc-600 dark:bg-zinc-800 dark:text-zinc-300";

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
      <If when={status() !== ""}>
        <Text testID="products-status" class="text-base text-zinc-500">{status()}</Text>
      </If>

      <If when={error() !== ""}>
        <ErrorBanner testID="products-error" text={error()} />
      </If>

      <View class="flex-1 flex-row gap-3">
        <View class="w-56 gap-2">
          <Text class="text-base text-zinc-500">Categories</Text>
          <Scroll class="flex-1">
            <View class="gap-1 pr-1">
              <View
                role="button"
                testID="category-row-all"
                accessibilityLabel="All products"
                onPress={() => {
                  selectedCategoryID.set("");
                  mode.set("list");
                  error.set("");
                }}
                class={
                  selectedCategoryID() === "" && mode() === "list"
                    ? "min-h-11 justify-center rounded-lg bg-zinc-900 px-4 py-3 dark:bg-zinc-100"
                    : "min-h-11 justify-center rounded-lg px-4 py-3 active:bg-zinc-100 dark:active:bg-zinc-900"
                }
              >
                <Text class={selectedCategoryID() === "" && mode() === "list" ? "text-base text-white dark:text-zinc-900" : "text-base text-zinc-700 dark:text-zinc-200"}>
                  All products
                </Text>
              </View>
              <Each of={categories()} key={(c: any) => c.id}>
                {(c: any) => (
                  <View
                    role="button"
                    testID={"category-row-" + c().id}
                    accessibilityLabel={"Category " + c().name}
                    onPress={() => {
                      selectedCategoryID.set(c().id);
                      mode.set("list");
                      error.set("");
                    }}
                    class={
                      selectedCategoryID() === c().id && mode() === "list"
                        ? "min-h-11 flex-row items-center justify-between gap-2 rounded-lg bg-zinc-900 px-4 py-3 dark:bg-zinc-100"
                        : "min-h-11 flex-row items-center justify-between gap-2 rounded-lg px-4 py-3 active:bg-zinc-100 dark:active:bg-zinc-900"
                    }
                  >
                    <Text class={selectedCategoryID() === c().id && mode() === "list" ? "text-base text-white dark:text-zinc-900" : "text-base text-zinc-700 dark:text-zinc-200"}>
                      {c().name}
                    </Text>
                    <If when={!c().active}>
                      <Text class={chip}>Hidden</Text>
                    </If>
                  </View>
                )}
              </Each>
            </View>
          </Scroll>
          <View
            role="button"
            testID="category-new"
            accessibilityLabel="New category"
            onPress={startNewCategory}
            class="min-h-12 items-center justify-center rounded-xl border border-zinc-300 py-3 active:bg-zinc-100 dark:border-zinc-700 dark:active:bg-zinc-900"
          >
            <Text class="text-base font-medium text-zinc-900 dark:text-zinc-100">New category</Text>
          </View>
        </View>

        <View class="flex-1 gap-3">
          <If when={mode() === "list"}>
            <View class="gap-2">
              <Text class="text-2xl font-semibold text-zinc-900 dark:text-zinc-100">
                {selectedCategory() ? selectedCategory().name : "All products"}
              </Text>
              <View class="flex-row flex-wrap items-center gap-2">
                <If when={selectedCategory() !== undefined}>
                  <View role="button" testID="category-edit" accessibilityLabel="Edit category" onPress={startEditCategory} class={link}>
                    <Text class="text-base text-zinc-600 dark:text-zinc-300">Edit category</Text>
                  </View>
                </If>
                <Button testID="product-new" text="New product" variant="primary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={startNewProduct} />
              </View>
            </View>
            <Scroll class="flex-1">
              <View class="max-w-4xl gap-3 pr-1 pb-4">
                <If when={productsFor().length === 0}>
                  <Text testID="products-empty" class="text-base text-zinc-500">
                    No products here yet.
                  </Text>
                </If>
                <Each of={productsFor()} key={(p: any) => p.id}>
                  {(p: any) => (
                    <View
                      role="button"
                      testID={"product-row-" + p().id}
                      accessibilityLabel={"Edit " + p().name}
                      onPress={() => startEditProduct(p())}
                      class="min-h-16 gap-1 rounded-xl border border-zinc-200 px-4 py-3 active:bg-zinc-100 dark:border-zinc-800 dark:active:bg-zinc-900"
                    >
                      <View class="flex-row items-center justify-between gap-2">
                        <Text class="flex-1 text-lg text-zinc-900 dark:text-zinc-100">{p().name}</Text>
                        <Text class="text-lg text-zinc-500">{money(p().price)}</Text>
                      </View>
                      <Text class="text-sm text-zinc-500">
                        {p().taxCategoryID ? "Tax: " + p().taxCategoryID : "Country tax default"}
                      </Text>
                      <View class="flex-row flex-wrap items-center gap-2">
                        <If when={!p().active}>
                          <Text class={chip}>Hidden</Text>
                        </If>
                        <If when={(p().variants || []).length > 0}>
                          <Text class={chip}>{p().variants.length === 1 ? "1 variant" : p().variants.length + " variants"}</Text>
                        </If>
                      </View>
                    </View>
                  )}
                </Each>
              </View>
            </Scroll>
          </If>

          <If when={mode() === "category"}>
            <View class="max-w-2xl gap-4 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800">
              <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">
                {cID() === "" ? "New category" : "Edit category"}
              </Text>
              <View class="gap-1">
                <Text class="text-base text-zinc-500">Name</Text>
                <Input class="rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800" testID="category-name" value={cName()} onChange={({ value }: any) => cName.set(value)} />
              </View>
              <View
                role="button"
                testID="category-visible"
                accessibilityLabel="Toggle category visibility"
                onPress={() => cActive.set(!cActive())}
                class="min-h-11 justify-center self-start rounded-full bg-zinc-100 px-4 py-3 active:opacity-70 dark:bg-zinc-800"
              >
                <Text class="text-base text-zinc-700 dark:text-zinc-200">
                  {cActive() ? "Visible in POS" : "Hidden from POS"}
                </Text>
              </View>
              <If when={deleteOpen()}>
                <View class="gap-3 rounded-xl border border-zinc-200 p-3 dark:border-zinc-800">
                  <Text testID="category-delete-note" class="text-base text-zinc-600 dark:text-zinc-300">
                    This category has {String(categoryProductCount())} {plural(Number(categoryProductCount()), "product", "products")}. Move them to another category or delete them too.
                  </Text>
                  <If when={reassignOptions().length > 0}>
                    <View class="gap-1">
                      <Text class="text-base text-zinc-500">Move products to</Text>
                      <Select
                        style={{ height: 48, fontSize: 16 } as any}
                        testID="category-delete-target"
                        options={reassignOptions()}
                        value={reassignTo()}
                        onChange={({ value }: any) => reassignTo.set(value)}
                      />
                    </View>
                  </If>
                  <View class="flex-row flex-wrap items-center gap-2">
                    <If when={reassignOptions().length > 0}>
                      <Button testID="category-delete-reassign" text="Move products and delete" variant="primary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={() => deleteCategoryNow("reassign", reassignTo())} />
                    </If>
                    <Button testID="category-delete-all" text="Delete products too" variant="danger" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={() => deleteCategoryNow("delete_all", "")} />
                    <Button testID="category-delete-cancel" text="Cancel delete" variant="secondary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={() => deleteOpen.set(false)} />
                  </View>
                </View>
              </If>
              <If when={!deleteOpen()}>
                <View class="flex-row flex-wrap items-center gap-2 pt-2">
                  <If when={cID() !== ""}>
                    <Button testID="category-delete" text="Delete" variant="danger" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={removeCategory} />
                  </If>
                  <Button testID="category-cancel" text="Cancel" variant="secondary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={() => mode.set("list")} />
                  <Button testID="category-save" text="Save category" variant="primary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={submitCategory} />
                </View>
              </If>
            </View>
          </If>

          <If when={mode() === "product"}>
            <View class="max-w-2xl flex-1 gap-4 rounded-2xl border border-zinc-200 p-5 dark:border-zinc-800">
              <Text class="text-xl font-semibold text-zinc-900 dark:text-zinc-100">
                {pID() === "" ? "New product" : "Edit product"}
              </Text>
              <Scroll class="flex-1">
                <View class="gap-3 pb-3 pr-1">
                  <View class="gap-1">
                    <Text class="text-base text-zinc-500">Name</Text>
                    <Input class="rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800" testID="product-name" value={pName()} onChange={({ value }: any) => pName.set(value)} />
                  </View>
                  <View class="w-48 gap-1">
                    <Text class="text-base text-zinc-500">Price</Text>
                    <Input
                      class="rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800"
                      testID="product-price"
                      value={pPrice()}
                      keyboardType="decimal-pad"
                      onChange={({ value }: any) => pPrice.set(value)}
                    />
                  </View>
                  <View class="gap-1">
                    <Text class="text-base text-zinc-500">Category</Text>
                    <Select
                      style={{ height: 48, fontSize: 16 } as any}
                      testID="product-category"
                      options={categoryOptions()}
                      value={pCategory()}
                      onChange={({ value }: any) => pCategory.set(value)}
                    />
                  </View>
                  <View class="gap-1">
                    <Text class="text-base text-zinc-500">Description</Text>
                    <Input class="rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800" testID="product-description" value={pDesc()} onChange={({ value }: any) => pDesc.set(value)} />
                  </View>
                  <View
                    role="button"
                    testID="product-visible"
                    accessibilityLabel="Toggle product availability"
                    onPress={() => pActive.set(!pActive())}
                    class="min-h-11 justify-center self-start rounded-full bg-zinc-100 px-4 py-3 active:opacity-70 dark:bg-zinc-800"
                  >
                    <Text class="text-base text-zinc-700 dark:text-zinc-200">
                      {pActive() ? "Available in POS" : "Hidden from POS"}
                    </Text>
                  </View>

                  <View
                    role="button"
                    testID="product-advanced"
                    accessibilityLabel="Advanced product options"
                    onPress={() => advanced.set(!advanced())}
                    class="min-h-11 justify-center self-start rounded-lg px-2 py-3 active:opacity-60"
                  >
                    <Text class="text-base font-medium text-zinc-600 dark:text-zinc-300">
                      {advanced() ? "Hide advanced" : "Advanced"}
                    </Text>
                  </View>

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
                    <View class="gap-3 rounded-xl bg-zinc-50 p-3 dark:bg-zinc-900">
                      <View class="gap-1">
                        <Text class="text-base text-zinc-500">SKU</Text>
                        <Input class="rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800" testID="product-sku" value={pSKU()} onChange={({ value }: any) => pSKU.set(value)} />
                      </View>
                      <View class="gap-1">
                        <Text class="text-base text-zinc-500">Tax category override</Text>
                        <Select
                          style={{ height: 48, fontSize: 16 } as any}
                          testID="product-tax-category"
                          options={taxOptions()}
                          value={pTaxCategory()}
                          onChange={({ value }: any) => pTaxCategory.set(value)}
                        />
                      </View>
                      <View class="gap-1">
                        <Text class="text-base text-zinc-500">Tax behavior</Text>
                        <Select
                          style={{ height: 48, fontSize: 16 } as any}
                          testID="product-tax-behavior"
                          options={taxBehaviors}
                          value={pTaxBehavior()}
                          onChange={({ value }: any) => pTaxBehavior.set(value)}
                        />
                      </View>
                      <View class="gap-2">
                        <View class="flex-row items-center justify-between">
                          <Text class="text-base text-zinc-500">Variants</Text>
                          <Button testID="variant-add" text="Add variant" variant="secondary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={addVariant} />
                        </View>
                        <Each of={pVariants()} key={(v: any) => v.key}>
                          {(v: any) => (
                            <View class="gap-2 rounded-lg border border-zinc-200 p-2 dark:border-zinc-800">
                              <View class="gap-1">
                                <Text class="text-base text-zinc-500">Variant name</Text>
                                <Input
                                  class="rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800"
                                  testID={"variant-name-" + v().key}
                                  value={v().name}
                                  onChange={({ value }: any) => updateVariant(v().key, "name", value)}
                                />
                              </View>
                              <View class="w-40 gap-1">
                                <Text class="text-base text-zinc-500">Price</Text>
                                <Input
                                  class="rounded-lg bg-zinc-100 px-3 py-3 text-base dark:bg-zinc-800"
                                  testID={"variant-price-" + v().key}
                                  value={v().price}
                                  keyboardType="decimal-pad"
                                  onChange={({ value }: any) => updateVariant(v().key, "price", value)}
                                />
                              </View>
                              <View
                                role="button"
                                testID={"variant-remove-" + v().key}
                                accessibilityLabel="Remove variant"
                                onPress={() => removeVariant(v().key)}
                                class="min-h-11 justify-center self-start rounded-lg px-3 py-3 active:bg-zinc-100 dark:active:bg-zinc-800"
                              >
                                <Text class="text-base text-zinc-500">Remove variant</Text>
                              </View>
                            </View>
                          )}
                        </Each>
                        <If when={pVariants().length === 0}>
                          <Text class="text-base text-zinc-500">One price for this product.</Text>
                        </If>
                      </View>
                    </View>
                  </If>
                </View>
              </Scroll>
              <View class="flex-row flex-wrap items-center gap-2 border-t border-zinc-200 pt-3 dark:border-zinc-800">
                <If when={pID() !== ""}>
                  <Button testID="product-delete" text="Delete" variant="danger" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={removeProduct} />
                </If>
                <Button testID="product-cancel" text="Cancel" variant="secondary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={() => mode.set("list")} />
                <Button testID="product-save" text="Save product" variant="primary" style={{ height: 48 }} textStyle={{ fontSize: 16 } as any} onPress={submitProduct} />
              </View>
            </View>
          </If>
        </View>
      </View>
    </View>
  );
}
