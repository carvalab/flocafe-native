// Native Linux control crops for the D5 specimen sheet (docs/spec/ux-polish.md):
// libadwaita's own widgets in the same states and the same crop sizes as
// app/specimen.ts, saved as <out>/<scheme>/native-<part>-<state>.png.
// The controls are real GtkButton, GtkToggleButton, GtkEntry, GtkListBoxRow,
// GtkLabel and GtkButton widgets styled by libadwaita's stylesheet; states use
// GTK's own widget state flags (PRELIGHT hover, CHECKED selected, focus,
// insensitive disabled) and window focus, not drawn fakes.
// Build: cc $(pkg-config --cflags libadwaita-1) scripts/refs/gtk-controls.c
//          $(pkg-config --libs libadwaita-1) -o /tmp/gtk-controls
// Run under xvfb: GTK_THEME=Adwaita ADW_DEBUG_COLOR_SCHEME=prefer-light
//          /tmp/gtk-controls <out>/light
// The sheet has no Linux reference for "sheet" state rest: libadwaita 1.5
// (Ubuntu 24.04) has no bottom sheet widget (AdwBottomSheet is newer).
// Each window is the part's crop size plus MARGIN on each side, and the centre
// is cropped back to the crop size, so the window's rounded corner and edge
// stay out of the crop (same rule as app/specimen.ts and the other OS samples).
#include <adwaita.h>
#include <gsk/gsk.h>
#include <gsk/gskcairorenderer.h>
#include <stdio.h>
#include <string.h>

typedef struct {
  const char *part;
  const char *states[6];
  int w, h;
} Part;

static const Part parts[] = {
    {"button-primary", {"rest", "hover", "focus", "disabled", NULL}, 180, 72},
    {"button-secondary", {"rest", "hover", "focus", "disabled", NULL}, 180, 72},
    {"button-plain", {"rest", "focus", "disabled", NULL}, 180, 72},
    {"chip-on", {"rest", "focus", "disabled", NULL}, 140, 72},
    {"chip-off", {"rest", "hover", "focus", "disabled", NULL}, 140, 72},
    {"field-empty", {"rest", "focus", NULL}, 260, 96},
    {"field-filled", {"rest", "focus", "disabled", NULL}, 260, 96},
    {"row", {"rest", "hover", "focus", "selected", "disabled", NULL}, 260, 76},
    {"page-header", {"rest", NULL}, 260, 80},
    {"numpad-key", {"rest", "hover", "focus", NULL}, 96, 80},
};

// app/specimen.ts SPECIMEN_MARGIN: extra points on each side of the part.
#define MARGIN 24

static GtkWidget *state_widget = NULL; // the widget the state is set on
static GtkWidget *focus_widget = NULL;

static int has(const char *state, const char *want) { return strcmp(state, want) == 0; }

// build returns the content for one part in the given state, in a box that
// centres it as the specimen entry does.
static GtkWidget *build(const char *part, const char *state, int w, int h) {
  GtkWidget *box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
  gtk_widget_set_halign(box, GTK_ALIGN_CENTER);
  gtk_widget_set_valign(box, GTK_ALIGN_CENTER);
  state_widget = focus_widget = NULL;

  if (has(part, "button-primary") || has(part, "button-secondary") || has(part, "button-plain") ||
      has(part, "numpad-key")) {
    GtkWidget *b = gtk_button_new_with_label(has(part, "button-primary") ? "Save" :
                                             has(part, "button-secondary") ? "Cancel" :
                                             has(part, "button-plain") ? "More" : "7");
    if (has(part, "button-primary")) gtk_widget_add_css_class(b, "suggested-action");
    if (has(part, "button-plain")) gtk_widget_add_css_class(b, "flat");
    if (has(part, "numpad-key")) gtk_widget_set_size_request(b, 84, 46);
    state_widget = b;
    if (has(state, "focus")) focus_widget = b;
    gtk_box_append(GTK_BOX(box), b);
  } else if (has(part, "chip-on") || has(part, "chip-off")) {
    GtkWidget *t = gtk_toggle_button_new_with_label("All");
    gtk_widget_add_css_class(t, "pill");
    gtk_toggle_button_set_active(GTK_TOGGLE_BUTTON(t), has(part, "chip-on"));
    state_widget = t;
    if (has(state, "focus")) focus_widget = t;
    gtk_box_append(GTK_BOX(box), t);
  } else if (has(part, "field-empty") || has(part, "field-filled")) {
    gtk_box_set_spacing(GTK_BOX(box), 4);
    GtkWidget *label = gtk_label_new("Name");
    gtk_widget_set_halign(label, GTK_ALIGN_START);
    GtkWidget *e = gtk_entry_new();
    gtk_widget_set_size_request(e, w - 40, -1);
    gtk_editable_set_text(GTK_EDITABLE(e), has(part, "field-filled") ? "Ada" : "");
    gtk_entry_set_placeholder_text(GTK_ENTRY(e), has(part, "field-empty") ? "Your name" : NULL);
    gtk_box_append(GTK_BOX(box), label);
    if (!has(state, "focus")) gtk_editable_select_region(GTK_EDITABLE(e), 0, 0);
    gtk_box_append(GTK_BOX(box), e);
    state_widget = e;
    if (has(state, "focus")) focus_widget = e;
  } else if (has(part, "row")) {
    GtkWidget *lb = gtk_list_box_new();
    gtk_widget_add_css_class(lb, "navigation-sidebar");
    gtk_widget_set_size_request(lb, w - 40, -1);
    GtkWidget *r = gtk_list_box_row_new();
    gtk_list_box_row_set_child(GTK_LIST_BOX_ROW(r), gtk_label_new("Item one"));
    gtk_list_box_append(GTK_LIST_BOX(lb), r);
    if (has(state, "selected")) gtk_list_box_select_row(GTK_LIST_BOX(lb), GTK_LIST_BOX_ROW(r));
    gtk_box_append(GTK_BOX(box), lb);
    state_widget = r;
    if (has(state, "focus")) focus_widget = r;
  } else if (has(part, "page-header")) {
    GtkWidget *t = gtk_label_new("Settings");
    gtk_widget_add_css_class(t, "title-1");
    state_widget = t;
    if (has(state, "focus")) focus_widget = t;
    gtk_box_append(GTK_BOX(box), t);
  }

  if (state_widget != NULL) {
    if (has(state, "hover")) gtk_widget_set_state_flags(state_widget, GTK_STATE_FLAG_PRELIGHT, FALSE);
    if (has(state, "selected") && !GTK_IS_LIST_BOX_ROW(state_widget))
      gtk_widget_set_state_flags(state_widget, GTK_STATE_FLAG_CHECKED, FALSE);
    if (has(state, "disabled")) gtk_widget_set_sensitive(state_widget, FALSE);
  }
  return box;
}

static void settle(void) {
  for (int i = 0; i < 200; i++)
    while (g_main_context_iteration(NULL, FALSE)) {
    }
}

static void capture(GtkWidget *win, GtkWidget *content, const char *path, int w, int h) {
  const int ww = w + 2 * MARGIN, wh = h + 2 * MARGIN;
  settle();
  // Wait for the first frame, so the widget is mapped and styled.
  gint64 end = g_get_monotonic_time() + 5 * G_USEC_PER_SEC;
  while (!gtk_widget_get_mapped(content) && g_get_monotonic_time() < end) settle();
  if (focus_widget != NULL) {
    gtk_widget_grab_focus(focus_widget);
  } else {
    // GTK focuses a window's first focusable widget when it shows; a rest
    // crop must not show the focus ring or a text selection.
    gtk_window_set_focus(GTK_WINDOW(win), NULL);
  }
  settle();
  GskRenderer *r = gsk_cairo_renderer_new();
  GError *err = NULL;
  if (!gsk_renderer_realize(r, NULL, &err)) {
    fprintf(stderr, "gtk-controls: renderer: %s\n", err ? err->message : "unknown");
    g_clear_error(&err);
    exit(1);
  }
  // Snapshot the window, so the crop has libadwaita's own window background.
  GskRenderNode *node = NULL;
  for (int try = 0; try < 20 && node == NULL; try++) {
    GdkPaintable *p = gtk_widget_paintable_new(win);
    GtkSnapshot *snap = gtk_snapshot_new();
    gdk_paintable_snapshot(p, snap, ww, wh);
    node = gtk_snapshot_free_to_node(snap);
    g_object_unref(p);
    if (node == NULL) settle();
  }
  if (node == NULL) {
    // shortcut: an older GTK (CI's) can give no node for one crop; skip that pair
    // (specimen.html lists it as missing) instead of losing every other crop.
    fprintf(stderr, "gtk-controls: empty snapshot for %s, skipped\n", path);
    gsk_renderer_unrealize(r);
    g_object_unref(r);
    return;
  }
  graphene_rect_t rect = GRAPHENE_RECT_INIT(0, 0, ww, wh);
  GdkTexture *tex = gsk_renderer_render_texture(r, node, &rect);
  if (tex == NULL || gdk_texture_get_width(tex) != ww || gdk_texture_get_height(tex) != wh) {
    fprintf(stderr, "gtk-controls: could not render %s\n", path);
    exit(1);
  }
  // Crop the centre to the part's crop size (MARGIN on each side).
  gsize stride = (gsize)ww * 4, out_stride = (gsize)w * 4;
  guchar *pixels = g_malloc(stride * wh), *out = g_malloc(out_stride * h);
  gdk_texture_download(tex, pixels, stride);
  for (int y = 0; y < h; y++)
    memcpy(out + (gsize)y * out_stride,
           pixels + (gsize)(y + MARGIN) * stride + (gsize)MARGIN * 4, out_stride);
  g_free(pixels);
  GBytes *bytes = g_bytes_new_take(out, out_stride * h);
  GdkTexture *crop = gdk_memory_texture_new(w, h, gdk_texture_get_format(tex), bytes, out_stride);
  g_bytes_unref(bytes);
  if (crop == NULL || !gdk_texture_save_to_png(crop, path)) {
    fprintf(stderr, "gtk-controls: could not write %s\n", path);
    exit(1);
  }
  g_object_unref(crop);
  g_object_unref(tex);
  gsk_render_node_unref(node);
  gsk_renderer_unrealize(r);
  g_object_unref(r);
}

int main(int argc, char **argv) {
  if (argc != 2) {
    fprintf(stderr, "usage: gtk-controls <out-dir>\n");
    return 2;
  }
  adw_init();
  for (size_t i = 0; i < sizeof(parts) / sizeof(parts[0]); i++) {
    const Part *pt = &parts[i];
    for (int s = 0; pt->states[s] != NULL; s++) {
      GtkWidget *win = gtk_window_new();
      gtk_window_set_decorated(GTK_WINDOW(win), FALSE);
      gtk_window_set_default_size(GTK_WINDOW(win), pt->w + 2 * MARGIN, pt->h + 2 * MARGIN);
      GtkWidget *content = build(pt->part, pt->states[s], pt->w, pt->h);
      gtk_window_set_child(GTK_WINDOW(win), content);
      gtk_window_present(GTK_WINDOW(win));
      settle();
      char path[512];
      snprintf(path, sizeof(path), "%s/native-%s-%s.png", argv[1], pt->part, pt->states[s]);
      capture(win, content, path, pt->w, pt->h);
      gtk_window_destroy(GTK_WINDOW(win));
      settle();
    }
  }
  return 0;
}
