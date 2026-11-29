// <cvp-scrub>: drag a number left or right to change it, explorable-explanation style.
//
//   <cvp-scrub><input type="number" value="12" min="0" max="100" step="1" aria-label="Rate"></cvp-scrub>
//
// Progressive enhancement of the native <input type="number"> inside it: without JS
// it is still a working number field, and keyboard / screen-reader use is the
// input's own. Dragging fires the input's normal `input` and `change` events.
// Its shadow root ships as Declarative Shadow DOM from template.html.

const PX_PER_STEP = 4;
const DRAG_THRESHOLD = 3;

class CvpScrub extends HTMLElement {
  #internals = this.attachInternals();
  #abort = null;
  #drag = null;

  get input() {
    return this.querySelector('input[type="number"]');
  }

  connectedCallback() {
    // Runs again if the element moves; reset listeners instead of stacking them.
    this.#abort?.abort();
    this.#abort = new AbortController();
    const opts = { signal: this.#abort.signal };
    this.addEventListener("pointerdown", (e) => this.#down(e), opts);
    this.addEventListener("pointermove", (e) => this.#move(e), opts);
    this.addEventListener("pointerup", (e) => this.#up(e), opts);
    this.addEventListener("pointercancel", (e) => this.#up(e), opts);
  }

  disconnectedCallback() {
    this.#abort?.abort();
    this.#drag = null;
  }

  #down(e) {
    const input = this.input;
    if (!input || input.disabled || input.readOnly || e.button !== 0) return;
    this.#drag = { id: e.pointerId, x: e.clientX, start: Number(input.value) || 0, moved: false };
    // Capture now: a quick flick leaves the narrow input before the first pointermove.
    this.setPointerCapture(e.pointerId);
  }

  #move(e) {
    const drag = this.#drag;
    if (!drag || e.pointerId !== drag.id) return;
    const dx = e.clientX - drag.x;
    if (!drag.moved) {
      if (Math.abs(dx) < DRAG_THRESHOLD) return; // a plain click still edits the field
      drag.moved = true;
      this.#internals.states.add("scrubbing");
      getSelection()?.removeAllRanges();
    }
    e.preventDefault();

    const input = this.input;
    const step = Number(input.step) || 1;
    const min = input.min === "" ? -Infinity : Number(input.min);
    const max = input.max === "" ? Infinity : Number(input.max);
    const raw = drag.start + Math.round(dx / PX_PER_STEP) * step;
    const decimals = (String(step).split(".")[1] ?? "").length;
    const next = Math.min(max, Math.max(min, raw)).toFixed(decimals);
    if (input.value !== next) {
      input.value = next;
      input.dispatchEvent(new Event("input", { bubbles: true }));
    }
  }

  #up(e) {
    const drag = this.#drag;
    if (!drag || e.pointerId !== drag.id) return;
    this.#drag = null;
    if (!drag.moved) return;
    this.#internals.states.delete("scrubbing");
    this.input?.dispatchEvent(new Event("change", { bubbles: true }));
  }
}

if (!customElements.get("cvp-scrub")) customElements.define("cvp-scrub", CvpScrub);
