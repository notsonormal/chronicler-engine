package guardrails_test

import (
	"strings"
	"testing"

	"github.com/notsonormal/chronicler-engine/internal/guardrails"
)

func TestTheLayoutRuleFindsAnUntaggedReadAlsoThroughHelpers(t *testing.T) {
	t.Parallel()
	problems := guardrails.CheckLayoutTags(map[string]string{
		"tests/browser/support/chromium.ts": "export const needsLayout = chromium;\n",
		"tests/browser/support/box.ts": `export async function widthOf(part: Locator) {
  return (await part.boundingBox())!.width;
}
`,
		"tests/browser/a.spec.ts": `interface Scroll {
  scrollTop: number;
}

const top = (log: Element): number => log.scrollTop;

async function read(page: Page): Promise<{
  value: number;
}> {
  return page.evaluate(top);
}

test("direct", async ({ page }) => {
  await page.locator("p").evaluate((p) => p.getBoundingClientRect());
});

test("its own helper", async ({ page }) => {
  await read(page);
});

test(` + "`a support helper`" + `, async ({ page }) => {
  await widthOf(page.locator("p"));
});

test(
  "tagged",
  needsLayout,
  async ({ page }) => {
    await read(page);
  },
);

test("another word as the constant", slow, async () => {
  document.elementFromPoint(0, 0);
});

test("an assertion on the viewport", async ({ page }) => {
  await expect(page.locator("p")).toBeInViewport();
});

// offsetWidth in a comment reads nothing.
test("no layout", async ({ page }) => {
  await page.read();
});
`,
	})
	var lines []string
	for _, p := range problems {
		where, _, _ := strings.Cut(p, ": ")
		lines = append(lines, strings.TrimPrefix(where, "tests/browser/a.spec.ts:"))
	}
	if got, want := strings.Join(lines, " "), "13 17 21 33 37"; got != want {
		t.Fatalf("problems on lines %q, want %q:\n%s", got, want, strings.Join(problems, "\n"))
	}
}

func TestTheLayoutRuleFailsWhenItReadsNoTest(t *testing.T) {
	t.Parallel()
	if problems := guardrails.CheckLayoutTags(map[string]string{}); len(problems) != 1 {
		t.Fatalf("problems: %v", problems)
	}
}
