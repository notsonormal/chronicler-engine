"""Unit tests for scripts/cdp.mjs."""

from __future__ import annotations

import json
import subprocess
import unittest
from pathlib import Path

CDP_SCRIPT = Path(__file__).resolve().parents[1] / "cdp.mjs"


def run_node_cdp_script(js_body: str) -> dict:
    """Run an ESM snippet against scripts/cdp.mjs and parse its JSON stdout."""
    script = f"""
import assert from 'node:assert/strict';
import vm from 'node:vm';
import {{ pathToFileURL }} from 'node:url';

const {{ clickStr, loadAllStr }} = await import(pathToFileURL({json.dumps(str(CDP_SCRIPT))}).href);

function makeFakeCdp(makeDocument) {{
  const doc = makeDocument();
  return {{
    async send(method, params) {{
      if (method === 'Runtime.enable') return {{}};
      if (method === 'Runtime.evaluate') {{
        const value = vm.runInNewContext(params.expression, {{ document: doc }});
        return {{ result: {{ value }} }};
      }}
      throw new Error('Unexpected CDP method: ' + method);
    }},
  }};
}}

{js_body}
"""
    proc = subprocess.run(
        ["node", "--input-type=module", "-"],
        input=script,
        text=True,
        capture_output=True,
        check=False,
    )
    if proc.returncode != 0:
        raise AssertionError(
            f"node failed (exit {proc.returncode})\nstdout:\n{proc.stdout}\nstderr:\n{proc.stderr}"
        )
    return json.loads(proc.stdout)


class CdpClickTests(unittest.TestCase):
    def test_click_focuses_focusable_element_before_clicking(self):
        result = run_node_cdp_script(
            """
const events = [];
let focusOptions = null;
const cdp = makeFakeCdp(() => ({
  querySelector(selector) {
    assert.equal(selector, '#cmd');
    return {
      tagName: 'INPUT',
      textContent: '',
      scrollIntoView() { events.push('scrollIntoView'); },
      focus(options) { events.push('focus'); focusOptions = options; },
      click() { events.push('click'); },
    };
  },
}));
const output = await clickStr(cdp, 'sid-1', '#cmd');
console.log(JSON.stringify({ output, events, focusOptions }));
"""
        )
        self.assertEqual(result["output"], 'Clicked <INPUT> ""')
        self.assertEqual(result["events"], ["scrollIntoView", "focus", "click"])
        self.assertEqual(result["focusOptions"], {"preventScroll": True})

    def test_click_skips_focus_when_element_has_no_focus_method(self):
        result = run_node_cdp_script(
            """
const events = [];
const cdp = makeFakeCdp(() => ({
  querySelector() {
    return {
      tagName: 'svg',
      textContent: '  icon  ',
      scrollIntoView() { events.push('scrollIntoView'); },
      click() { events.push('click'); },
    };
  },
}));
const output = await clickStr(cdp, 'sid-1', '#icon');
console.log(JSON.stringify({ output, events }));
"""
        )
        self.assertEqual(result["output"], 'Clicked <svg> "icon"')
        self.assertEqual(result["events"], ["scrollIntoView", "click"])

    def test_click_throws_when_element_is_missing(self):
        result = run_node_cdp_script(
            """
const cdp = makeFakeCdp(() => ({
  querySelector() { return null; },
}));
let message = null;
try {
  await clickStr(cdp, 'sid-1', '#missing');
} catch (err) {
  message = err.message;
}
console.log(JSON.stringify({ message }));
"""
        )
        self.assertEqual(result["message"], "Element not found: #missing")

    def test_loadall_focuses_before_clicking(self):
        result = run_node_cdp_script(
            """
const events = [];
let calls = 0;
const button = {
  tagName: 'BUTTON',
  textContent: 'Load more',
  scrollIntoView() { events.push('scrollIntoView'); },
  focus() { events.push('focus'); },
  click() { events.push('click'); },
};
const cdp = makeFakeCdp(() => ({
  querySelector() {
    calls += 1;
    // Calls 1 (exists) and 2 (click) see the button; call 3 (next exists) sees null.
    return calls <= 2 ? button : null;
  },
}));
const output = await loadAllStr(cdp, 'sid-1', '#more', 0);
console.log(JSON.stringify({ output, events }));
"""
        )
        self.assertEqual(result["output"], 'Clicked "#more" 1 time(s) until it disappeared')
        self.assertEqual(result["events"], ["scrollIntoView", "focus", "click"])

    def test_cli_help_executes_main(self):
        proc = subprocess.run(
            ["node", str(CDP_SCRIPT), "--help"],
            text=True,
            capture_output=True,
            check=False,
        )
        self.assertEqual(proc.returncode, 0, proc.stderr)
        self.assertIn("Usage: cdp <command> [args]", proc.stdout)


if __name__ == "__main__":
    unittest.main()
