# Spell art

The engraved glyph icons for the touch deck's Cast levels (plan 3e, #779):
one per spell school (`schools/`), one for Rhetoric and one per Rhetoric verb
(`rhetoric/`), and one per player spell (`spells/<spell id>.png`). They ship
at `_datafiles/html/public/static/images/{schools,spells,rhetoric}/`, 64px
transparent PNGs of dark umber ink.

The style is "A", picked by the owner and Malia on 2026-12-05: a simple bold
engraved glyph in dark umber ink, readable at 24 pixels. `manifest.yaml`
holds the prompt prefix and suffix, each icon's subject, and the id of the
generated source image (kept in the gitignored `.icongen/` store).

## Regenerating one icon

Never regenerate an approved icon without the owner's yes. When you have it,
generate with image-gen-mcp at quality `low` ONLY, 1024x1024, with the prompt
`style_prefix + subject + style_suffix` from the manifest, then put the new
image id in that icon's `source` and run the post-processor.

## Post-processor

```
python -I tools/mutation_art/postprocess.py --cut ink --size 64 \
    --manifest tools/spell_art/manifest.yaml --src .icongen/images/<yyyy>/<mm>/<dd> \
    --out-dir _datafiles/html/public/static/images
```

`internal/guards/spell_art_guard_test.go` holds the set: every shipped player
spell, school and Rhetoric verb has its PNG, and no stray PNG sits beside them.
