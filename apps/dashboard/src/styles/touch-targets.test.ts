import { readFileSync } from "node:fs";
import path from "node:path";
import { expect, it } from "vitest";

const src = path.resolve(process.cwd(), "src");
const css = readFileSync(path.join(src, "styles/opendashboards/components.css"), "utf8");
const layout = readFileSync(path.join(src, "features/workspace/Layout.tsx"), "utf8");
const toolbar = readFileSync(path.join(src, "components/shared/Toolbar.tsx"), "utf8");
const mail = readFileSync(path.join(src, "features/workspace/pages/Mail.tsx"), "utf8");

it("gives coarse-pointer controls a 44px target without changing the desktop chip height", () => {
  expect(css).toMatch(/\.od-chip \{[^}]*height: 24px/);
  const coarse = css.slice(css.indexOf("@media (pointer: coarse)"));
  expect(coarse).toContain("min-width: 44px");
  expect(coarse).toContain("min-height: 44px");
  expect(coarse).toContain(".touch-target");
  expect(coarse).toContain(".od-chip");
  expect(coarse).toContain(".od-chips");
});

it("marks the nav, search, theme, and Find controls as touch targets", () => {
  expect(layout).toContain('className="touch-target md:hidden"');
  expect(layout).toContain('className="touch-target gap-2"');
  expect(toolbar).toContain('className="touch-target"');
  expect(mail).toContain('className="touch-target h-7"');
});
