// Specimen sheet table (docs/spec/ux-polish.md D5): each kit part of app/ui/
// in each state the nsgo/test API can drive, and the crop size the window
// opens at, so the window screenshot is the 2x-comparable crop. Both the
// specimen test and app/zz-specimen.tsx read this table.
//
// States the API cannot drive: pressed. nsgo/test v0.2.0 (tsxtest.go:807-872)
// has no press-down step; press() releases before the next step, so no
// screenshot sees the active: styles. hover, focus (Tab or type), selected
// and disabled are driven.
export type SpecimenPart = {
  part: string; // file stem: specimen-<part>-<state>.png
  states: string[];
  width: number; // window points; the screenshot is the crop
  height: number;
};

export const specimenParts: SpecimenPart[] = [
  { part: "button-primary", states: ["rest", "hover", "focus", "disabled"], width: 180, height: 72 },
  { part: "button-secondary", states: ["rest", "hover", "focus", "disabled"], width: 180, height: 72 },
  { part: "button-plain", states: ["rest", "focus", "disabled"], width: 180, height: 72 },
  { part: "chip-on", states: ["rest", "focus", "disabled"], width: 140, height: 72 },
  { part: "chip-off", states: ["rest", "hover", "focus", "disabled"], width: 140, height: 72 },
  { part: "field-empty", states: ["rest", "focus"], width: 260, height: 96 },
  { part: "field-filled", states: ["rest", "focus", "disabled"], width: 260, height: 96 },
  { part: "row", states: ["rest", "hover", "focus", "selected", "disabled"], width: 260, height: 76 },
  { part: "page-header", states: ["rest"], width: 260, height: 80 },
  { part: "sheet", states: ["rest"], width: 360, height: 300 },
  { part: "numpad-key", states: ["rest", "hover", "focus"], width: 96, height: 80 },
];
