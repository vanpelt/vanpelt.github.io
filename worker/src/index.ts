// Share-image worker.
//
// GET /<page-path>/og.png fetches <SITE_ORIGIN>/<page-path>/, reads its
// og:* / article:* meta tags, and renders a 1200x630 PNG card. Because the
// text comes from the published page rather than the query string, nobody can
// make the worker render arbitrary text, and no signing secret is needed.
import { ImageResponse, loadGoogleFont } from "workers-og";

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
			fonts: [
				{ name: "Inter", data: await loadGoogleFont({ family: "Inter", weight: 400 }), weight: 400 },
				{ name: "Inter", data: await loadGoogleFont({ family: "Inter", weight: 700 }), weight: 700 },
			],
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

// Placeholder card design. Restyle it during the design pass; this is
// Satori-flavored HTML, so every multi-child element needs display:flex.
async function card(meta: PageMeta): Promise<string> {
	const title = meta["og:title"] ?? "";
	const site = meta["og:site_name"] ?? "";
	const desc = meta["og:description"] ?? "";
	const published = meta["article:published_time"];
	const kicker = published
		? new Date(published).toLocaleDateString("en-US", { year: "numeric", month: "long", day: "numeric", timeZone: "UTC" })
		: new URL(meta["og:url"] ?? "https://example.com").host;
	const titleSize = title.length > 60 ? 56 : title.length > 30 ? 68 : 84;

	return `
<div style="display:flex;flex-direction:column;justify-content:space-between;width:1200px;height:630px;padding:72px;background:#0b0b0f;color:#f4f4f5;font-family:Inter;">
  <div style="display:flex;font-size:28px;color:#a1a1aa;">${esc(kicker)}</div>
  <div style="display:flex;flex-direction:column;">
    <div style="display:flex;font-size:${titleSize}px;font-weight:700;line-height:1.1;letter-spacing:-0.02em;">${esc(title)}</div>
    ${title !== desc ? `<div style="display:flex;margin-top:24px;font-size:32px;line-height:1.35;color:#a1a1aa;">${esc(truncate(desc, 140))}</div>` : ""}
  </div>
  <div style="display:flex;font-size:30px;font-weight:700;">${title === site ? "" : esc(site)}</div>
</div>`;
}

function truncate(s: string, n: number): string {
	return s.length > n ? s.slice(0, n - 1).trimEnd() + "…" : s;
}

function esc(s: string): string {
	return s.replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" })[c]!);
}
