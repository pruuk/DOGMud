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

    it("renders Hood or Unhood in the worn-item context menu when hoodable", () => {
        assert.match(html, /if\s*\(\s*tile\.dataset\.hoodable\s*===\s*"1"\s*\)/);
        assert.match(html, /isHooded\s*\?\s*"Unhood"\s*:\s*"Hood"/);
        assert.match(html, /playerSend\(\s*isHooded\s*\?\s*"unhood"\s*:\s*"hood"\s*\)/);
    });
});
