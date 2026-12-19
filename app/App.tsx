import { mount, safeAreaInsets, signal, Text, View, windowSize } from "nsgo";
import { SidebarShell } from "nsgo/ui";
import { titleBar } from "nsgo/desktop";
import { Login } from "./screens/Login";
import { Dashboard } from "./screens/Dashboard";
import { Orders } from "./screens/Orders";
import { Pos } from "./screens/Pos";
import { Products } from "./screens/Products";
import { Staff } from "./screens/Staff";
import { Customers } from "./screens/Customers";
import { Inventory } from "./screens/Inventory";
import { Expenses } from "./screens/Expenses";
import { Settings } from "./screens/Settings";
import { Cash } from "./screens/Cash";
import { Tables } from "./screens/Tables";
import { allowed } from "app/perm";
import { showsMaterial } from "app/chrome";
import { currentUserID } from "./ui/session";
import { routeSignal, clearPOSOpen } from "./ui/navigation";
import { getAppearance, getPosWorkflow } from "app/settings";
import { getUpdates } from "app/updates";
import { setAutomaticChecks, setChannel } from "nsgo/updater";
import { applyTheme } from "./ui/theme";
import { look, chromeLook } from "./ui/look";
import { NavRow } from "./ui/NavRow";

type Route = { id: string; label: string; icon: string; roles: string[]; perm?: string; screen: () => any };

// Role map from FloCafe shared/permissions.ts and shared/role-permissions.ts.
const ALL = ["owner", "manager", "cashier", "server", "chef"];
const OWNER_MANAGER = ["owner", "manager"];
const OWNER_MANAGER_CASHIER = ["owner", "manager", "cashier"];
const SALES = ["owner", "manager", "cashier", "server"];

const routes: Route[] = [
  { id: "pos", label: "POS", icon: "shopping-cart", roles: OWNER_MANAGER_CASHIER, screen: () => <Pos /> },
  { id: "tables", label: "Tables", icon: "layout-grid", roles: ALL, perm: "tables.view", screen: () => <Tables /> },
  { id: "orders", label: "Orders", icon: "receipt-text", roles: SALES, screen: () => <Orders /> },
  { id: "products", label: "Products", icon: "package", roles: OWNER_MANAGER, screen: () => <Products /> },
  { id: "customers", label: "Customers", icon: "users", roles: SALES, screen: () => <Customers /> },
  { id: "staff", label: "Staff", icon: "user-cog", roles: OWNER_MANAGER, screen: () => <Staff /> },
  { id: "inventory", label: "Inventory", icon: "warehouse", roles: OWNER_MANAGER, screen: () => <Inventory /> },
  { id: "expenses", label: "Expenses", icon: "wallet", roles: OWNER_MANAGER, screen: () => <Expenses /> },
  { id: "dashboard", label: "Dashboard", icon: "chart-column", roles: ALL, perm: "dashboard.view", screen: () => <Dashboard /> },
  { id: "cash", label: "Cash", icon: "banknote", roles: OWNER_MANAGER_CASHIER, screen: () => <Cash /> },
  { id: "settings", label: "Settings", icon: "settings", roles: ALL, perm: "settings.view", screen: () => <Settings /> },
];

// railWidth is the collapsed sidebar's width, one 44 pt icon button with its padding.
const railWidth = 64;
// fullMinWidth is the narrowest the full sidebar drags to.
const fullMinWidth = 200;

function App() {
  const insets = safeAreaInsets();
  const user = signal<any>(null);
  const route = routeSignal;
  const openChoice = signal<any>(null);
  const sidebarWidth = signal(look.sidebarWidth);
  const headerBounds = signal<any>(null);
  // Shell chrome follows the window material: clear while it shows through.
  const chrome = () => chromeLook(showsMaterial());
  // The header clears the window controls where it overlaps them, with the
  // same inset rule as nsgo's <TitleBar> (nsgo-tsx desktop.go titleBarInsets).
  // The shell already pads its own header, so these insets are zero there.
  const titleBarPad = () => {
    const area = titleBar();
    const b = headerBounds();
    if (b === null || (area.left === 0 && area.right === 0)) return {};
    if (b.origin.y >= area.height || b.origin.y + b.size.height <= 0) return {};
    const rightGap = windowSize().width - (b.origin.x + b.size.width);
    const left = Math.max(area.left - b.origin.x, 0);
    const right = Math.max(area.right - rightGap, 0);
    if (left === 0 && right === 0) return {};
    return { paddingLeft: left, paddingRight: right };
  };
  const setHeaderBounds = (b: any) => {
    const prev = headerBounds();
    if (
      prev !== null &&
      prev.origin.x === b.origin.x &&
      prev.origin.y === b.origin.y &&
      prev.size.width === b.size.width &&
      prev.size.height === b.size.height
    )
      return;
    headerBounds.set(b);
  };
  const padding = () => ({
    paddingTop: 24 + insets().top,
    paddingRight: 24 + insets().right,
    paddingBottom: 24 + insets().bottom,
    paddingLeft: 24 + insets().left,
  });
  // The sidebar opens by default on a wide window, collapses to an icon rail
  // on a narrow one, and keeps the user's choice for the session.
  const sidebarOpen = () => (openChoice() === null ? windowSize().width >= 1200 : openChoice());
  // FloCafe gates surfaces with permissions (shared/permissions.ts); the role
  // list stays as a fallback for routes without a named permission.
  const allowedPerm = (id: string, perm: string) => {
    try {
      return Boolean(allowed(id, perm));
    } catch {
      return false;
    }
  };
  const visibleRoutes = () =>
    routes.filter(
      (r) =>
        r.roles.includes(user()?.role) &&
        ALL.includes(user()?.role) &&
        (!r.perm || allowedPerm(String(user()?.id || currentUserID()), r.perm)),
    );
  const screenLabel = () => {
    const current = visibleRoutes().find((r) => r.id === route());
    return current ? current.label : "";
  };
  const autoLock = signal(0);
  let lockTimer: any = null;
  const clearLock = () => {
    if (lockTimer !== null) {
      clearTimeout(lockTimer);
      lockTimer = null;
    }
  };
  const armLock = () => {
    clearLock();
    if (user() === null || autoLock() <= 0) return;
    lockTimer = setTimeout(() => {
      lockTimer = null;
      if (user() !== null) signOut();
    }, autoLock() * 60_000);
  };
  const signIn = (u: any) => {
    route.set("pos");
    user.set(u);
    const id = String(u?.id || "");
    try {
      applyTheme(String(getAppearance(id).themeMode || "system"));
    } catch {}
    try {
      const minutes = Number(getPosWorkflow(id).autoLockMinutes || "0");
      autoLock.set(minutes > 0 ? minutes : 0);
    } catch {
      autoLock.set(0);
    }
    try {
      const prefs: any = getUpdates(id);
      setAutomaticChecks(prefs.autoCheck !== false);
      setChannel(prefs.betaChannel ? "beta" : null);
    } catch {}
    armLock();
  };
  const signOut = () => {
    clearLock();
    user.set(null);
    clearPOSOpen();
    route.set("pos");
  };

  return (
    <View
      class="flex-1"
      onMouseMove={() => armLock()}
      onTouchStartCapture={() => armLock()}
      onPressDown={() => armLock()}
    >
      <If
        when={user() === null}
        else={
          // The shell stays open in both states: collapsed, its width is the rail's.
          <SidebarShell
            testID="shell"
            variant={look.os === "linux" ? 0 : 1}
            open={true}
            onOpenChange={() => openChoice.set(!sidebarOpen())}
            toggleAccessibilityLabel="Sidebar"
            resizeAccessibilityLabel="Resize sidebar"
            width={sidebarOpen() ? Math.max(sidebarWidth(), fullMinWidth) : railWidth}
            onWidthChange={({ width }: any) => {
              if (sidebarOpen()) sidebarWidth.set(Math.max(width, fullMinWidth));
            }}
            defaultWidth={look.sidebarWidth}
            // Plain props remake the shell and remount the screen: the rail
            // width fits the shell's 64 pt minimum, and the full width is
            // clamped to fullMinWidth in the app above.
            minWidth={railWidth}
            maxWidth={320}
            header={[
              <View
                testID="title-bar"
                class={"flex-1 self-stretch flex-row items-center " + chrome().titleBar}
                style={{ ...chrome().style, ...titleBarPad() }}
                onLayout={(e: any) => setHeaderBounds(e.bounds)}
              >
                <Text testID="screen-title" role="header" class={"text-base font-semibold " + look.text.primary}>
                  {screenLabel()}
                </Text>
              </View>,
            ]}
            // The state switch sits in its own If region: a signal read in a
            // shell slot remakes the shell and remounts the screen.
            sidebar={[
              <If
                when={sidebarOpen()}
                else={
                  <View testID="sidebar" class={"flex-1 items-center gap-1 px-2 pt-2 " + chrome().sidebar}>
                    {visibleRoutes().map((r) => (
                      <NavRow
                        testID={"nav-" + r.id}
                        icon={r.icon}
                        label={r.label}
                        selected={route() === r.id}
                        compact={true}
                        onPress={() => route.set(r.id)}
                      />
                    ))}
                  </View>
                }
              >
                <View testID="sidebar" class={"flex-1 gap-1 px-2 pt-2 " + chrome().sidebar}>
                  <Text role="header" class={"px-2 py-1 text-xs font-semibold " + look.text.secondary}>
                    FloCafe
                  </Text>
                  {visibleRoutes().map((r) => (
                    <NavRow
                      testID={"nav-" + r.id}
                      icon={r.icon}
                      label={r.label}
                      selected={route() === r.id}
                      onPress={() => route.set(r.id)}
                    />
                  ))}
                </View>
              </If>,
            ]}
            sidebarFooter={[
              <If
                when={sidebarOpen()}
                else={
                  <View class="flex-1 items-center">
                    <NavRow testID="sign-out" icon="log-out" label="Sign out" compact={true} onPress={signOut} />
                  </View>
                }
              >
                <>
                  <View class="flex-1">
                    <Text testID="signed-in-user" class={"text-base font-medium " + look.text.primary}>
                      {user()?.name}
                    </Text>
                  </View>
                  <NavRow testID="sign-out" label="Sign out" onPress={signOut} />
                </>
              </If>,
            ]}
            content={[
              <View class={"flex-1 gap-6 p-6 " + look.page}>
                <Each of={[route()]} key={(id) => id}>
                  {(id) => {
                    const current = visibleRoutes().find((r) => r.id === id()) ?? routes[0];
                    const Screen = current.screen;
                    return <Screen />;
                  }}
                </Each>
              </View>,
            ]}
          />
        }
      >
        <View class={"flex-1 " + look.page} style={padding()}>
          <Login onSignIn={signIn} />
        </View>
      </If>
    </View>
  );
}

mount(App);
