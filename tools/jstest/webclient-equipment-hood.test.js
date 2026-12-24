"use strict";

const { describe, it } = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");

const htmlPath = path.join(__dirname, "..", "..", "_datafiles", "html", "public", "webclient-pure.html");
const html = fs.readFileSync(htmlPath, "utf8");

describe("Equipment panel Hood/Unhood (plan 3g-3, §10.4)", () => {
    it("sets data-hoodable and data-hooded on worn tiles", () => {
        assert.match(html, /tile\.dataset\.hoodable\s*=\s*item\.hoodable\s*\?\s*"1"\s*:\s*"0"/);
        assert.match(html, /tile\.dataset\.hooded\s*=\s*item\.hooded\s*\?\s*"1"\s*:\s*"0"/);
    });

    it("fetches worn-item actions (including server-computed Hood/Unhood) via Char.Inventory.Actions", () => {
        assert.match(html, /SendGMCP\("Char\.Inventory\.Actions"/);
        assert.match(html, /"Char\.InventoryActions":\s*function\(\)/);
        assert.match(html, /playerSend\(a\.command\)/);
    });
});
