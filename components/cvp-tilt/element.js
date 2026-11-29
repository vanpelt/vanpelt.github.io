// <cvp-tilt>: makes its contents lean toward the mouse while it hovers the card.
//
//   <a href="…"><article><cvp-tilt class="frame">…</cvp-tilt>…</article></a>
//
// Purely decorative. It only writes --px and --py (-1…1, 0 = centered) on itself;
// site.css turns those into a slight tilt and opposing image/glow shifts. It
// listens on the nearest enclosing link, so hovering anywhere on the card counts.
// Mouse only, and nothing at all for people who prefer reduced motion.

const reduced = matchMedia("(prefers-reduced-motion: reduce)");

class CvpTilt extends HTMLElement {
  #abort = null;
  #rect = null;
  #frame = 0;

  connectedCallback() {
    this.#abort?.abort();
    this.#abort = new AbortController();
    const opts = { signal: this.#abort.signal };
    const target = this.closest("a, article") ?? this;
    target.addEventListener("pointerenter", (e) => this.#enter(e), opts);
    target.addEventListener("pointermove", (e) => this.#move(e), opts);
    target.addEventListener("pointerleave", () => this.#reset(), opts);
  }

  disconnectedCallback() {
    this.#abort?.abort();
    cancelAnimationFrame(this.#frame);
  }

  #enter(e) {
    if (e.pointerType !== "mouse" || reduced.matches) return;
    // Measured once per hover: the card doesn't move under the pointer.
    this.#rect = this.getBoundingClientRect();
    this.#move(e);
  }

  #move(e) {
    const r = this.#rect;
    if (!r || e.pointerType !== "mouse") return;
    const clamp = (v) => Math.max(-1, Math.min(1, v));
    const x = clamp(((e.clientX - r.left) / r.width) * 2 - 1);
    const y = clamp(((e.clientY - r.top) / r.height) * 2 - 1);
    cancelAnimationFrame(this.#frame);
    this.#frame = requestAnimationFrame(() => {
      this.style.setProperty("--px", x.toFixed(3));
      this.style.setProperty("--py", y.toFixed(3));
    });
  }

  #reset() {
    this.#rect = null;
    cancelAnimationFrame(this.#frame);
    this.style.removeProperty("--px");
    this.style.removeProperty("--py");
  }
}

customElements.define("cvp-tilt", CvpTilt);
