import { bindings, defineConfig } from "cf/config";

export default defineConfig({
	worker: {
		name: "vanpelt-og",
		compatibilityDate: "2026-11-01",
		entrypoint: "src/index.ts",
		// Serves share images at https://og.cvp.sh/<page-path>/og.png
		domains: ["og.cvp.sh"],
		env: {
			// Where the static site lives; the worker reads page meta tags from here.
			// `make og` points it at the local site instead.
			SITE_ORIGIN: bindings.text(process.env.SITE_ORIGIN ?? "https://cvp.sh"),
		},
	},
});
