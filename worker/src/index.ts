// Share-image worker.
//
// GET /<page-path>/og.png fetches <SITE_ORIGIN>/<page-path>/, reads its
// og:* / article:* meta tags, and renders a 1200x630 PNG card. Because the
// text comes from the published page rather than the query string, nobody can
// make the worker render arbitrary text, and no signing secret is needed.
import { ImageResponse } from "workers-og";

interface Env {
	SITE_ORIGIN: string;
}

type PageMeta = Record<string, string>;

const CACHE_SECONDS = 60 * 60 * 24;

export default {
	async fetch(req: Request, env: Env, ctx: ExecutionContext): Promise<Response> {
		const url = new URL(req.url);
		if (req.method !== "GET" && req.method !== "HEAD") {
			return new Response("Method not allowed", { status: 405 });
		}
		if (!url.pathname.endsWith("/og.png")) {
			return new Response("Not found", { status: 404 });
		}

		const cache = caches.default;
		const cacheKey = new Request(url.origin + url.pathname); // ignore query strings
		const useCache = url.hostname !== "localhost"; // see design changes immediately in `wrangler dev`
		const hit = useCache && (await cache.match(cacheKey));
		if (hit) return hit;

		const pagePath = url.pathname.slice(0, -"og.png".length);
		const page = await fetch(new URL(pagePath, env.SITE_ORIGIN), {
			cf: { cacheTtl: 300 },
		});
		if (!page.ok) {
			return new Response("Page not found", { status: 404 });
		}

		const meta = await readMeta(page);
		const png = new ImageResponse(await card(meta), {
			width: 1200,
			height: 630,
			fonts: await siteFonts(),
		});

		const res = new Response(png.body, {
			headers: {
				"content-type": "image/png",
				"cache-control": `public, max-age=${CACHE_SECONDS}`,
			},
		});
		if (useCache) ctx.waitUntil(cache.put(cacheKey, res.clone()));
		return res;
	},
} satisfies ExportedHandler<Env>;

async function readMeta(res: Response): Promise<PageMeta> {
	const meta: PageMeta = {};
	await new HTMLRewriter()
		.on("meta", {
			element(el) {
				const key = el.getAttribute("property") ?? el.getAttribute("name");
				const value = el.getAttribute("content");
				if (key && value && !(key in meta)) meta[key] = value;
			},
		})
		.transform(res)
		.arrayBuffer();
	return meta;
}

// The site's palette (styles/site.css) and its two faces.
const C = {
	bg: "#16161b",
	cvp: "#22222a", // initials: a little brighter than on the site, so they read at thumbnail size
	text: "#f4f4f8",
	desc: "#aaabb9",
	label: "#898a99",
	rule: "#2d2d36",
	accent: "#aab4ff",
};

// Satori needs TTF/OTF, and workers-og's loader can't ask for italics, so ask
// Google Fonts directly: with no browser User-Agent it answers with TTF URLs.
const FACES = [
	{ name: "Newsreader", spec: "Newsreader:opsz,wght@72,300", weight: 300, style: "normal" },
	{ name: "Newsreader", spec: "Newsreader:ital,opsz,wght@1,72,300", weight: 300, style: "italic" },
	{ name: "Geist Mono", spec: "Geist+Mono:wght@400", weight: 400, style: "normal" },
] as const;

let fontCache: Promise<{ name: string; data: ArrayBuffer; weight: number; style: string }[]> | undefined;

function siteFonts() {
	fontCache ??= Promise.all(
		FACES.map(async (f) => {
			const css = await (await fetch(`https://fonts.googleapis.com/css2?family=${f.spec}`)).text();
			const src = css.match(/src: url\((.+?)\)/)?.[1];
			if (!src) throw new Error(`no font URL for ${f.spec}`);
			return { name: f.name, data: await (await fetch(src)).arrayBuffer(), weight: f.weight, style: f.style };
		}),
	).catch((err) => {
		fontCache = undefined; // don't pin a failed fetch for the isolate's lifetime
		throw err;
	});
	return fontCache;
}

// Satori-flavored HTML: every element with more than one child needs display:flex.
async function card(meta: PageMeta): Promise<string> {
	const title = meta["og:title"] ?? "";
	const site = meta["og:site_name"] ?? "";
	const desc = meta["og:description"] ?? "";
	const host = new URL(meta["og:url"] ?? "https://cvp.sh").host;
	const published = meta["article:published_time"];
	const isHome = title === site;
	const kicker = published
		? new Date(published).toLocaleDateString("en-US", { year: "numeric", month: "long", day: "numeric", timeZone: "UTC" })
		: isHome
			? "Playground · Writing · Talks"
			: host;
	const titleSize = title.length > 60 ? 64 : title.length > 30 ? 80 : 104;
	const letter = (ch: string) => `<div style="display:flex;">${ch}</div>`;

	// Whitespace between tags would become invisible flex items in Satori.
	return html`
<div style="display:flex;position:relative;width:1200px;height:630px;background:${C.bg};color:${C.text};font-family:Newsreader;overflow:hidden;">
  <div style="display:flex;flex-direction:column;align-items:center;position:absolute;top:-70px;right:40px;font-family:Newsreader;font-style:italic;font-weight:300;font-size:300px;line-height:0.86;color:${C.cvp};">
    ${letter("C")}${letter("V")}${letter("P")}
  </div>
  <div style="display:flex;flex-direction:column;justify-content:space-between;width:100%;height:100%;padding:68px 76px;">
    <div style="display:flex;align-items:center;font-family:'Geist Mono';font-size:22px;letter-spacing:0.14em;text-transform:uppercase;color:${C.label};">
      <div style="display:flex;width:28px;height:2px;margin-right:18px;background:${C.accent};"></div>${esc(kicker)}
    </div>
    <div style="display:flex;flex-direction:column;max-width:860px;">
      <div style="display:flex;font-size:${titleSize}px;font-weight:300;line-height:1.04;letter-spacing:-0.02em;">${esc(title)}</div>
      ${desc && title !== desc ? `<div style="display:flex;margin-top:28px;font-size:38px;font-weight:300;line-height:1.3;color:${C.desc};">${esc(truncate(desc, 130))}</div>` : ""}
    </div>
    <div style="display:flex;width:100%;flex-direction:row;align-items:center;padding-top:22px;border-top:1px solid ${C.rule};font-family:'Geist Mono';font-size:22px;color:${C.label};">
      <div style="display:flex;flex-grow:1;justify-content:flex-start;">${esc(isHome ? (meta["twitter:site"] ?? "") : site)}</div>
      <div style="display:flex;flex-shrink:0;">${esc(host)}</div>
    </div>
  </div>
</div>`;
}

// Template tag that drops the indentation between tags.
function html(strings: TemplateStringsArray, ...values: unknown[]): string {
	return String.raw({ raw: strings }, ...values).replace(/>\s+</g, "><").trim();
}

function truncate(s: string, n: number): string {
	return s.length > n ? s.slice(0, n - 1).trimEnd() + "…" : s;
}

function esc(s: string): string {
	return s.replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c]!);
}
