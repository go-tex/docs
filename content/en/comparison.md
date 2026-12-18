---
title: "Comparison with other projects"
weight: 36
---

# Comparison with other projects {#comparison}

How go-tex compares with the other TeX engines, TeX ports and nearby
typesetters. Every cell carries the page it was read on and the day it was read;
**unknown** means that page was opened and says nothing on that row. It does not
mean "no".

The facts about go-tex come from [`go-tex/engine`](https://github.com/go-tex/engine)
at its latest release. Its limits are stated in the same table, and the
divergences from the reference sources are tracked in
[go-tex/engine#700](https://github.com/go-tex/engine/issues/700).

{{< comparison >}}

## How this page is kept {#maintenance}

The table is generated from one file, `data/comparison.yaml`. Each cell holds a
value `v`, the page `s` it was read on and the day `d` it was read. A test
(`tools/comparecheck`) runs in the docs CI and fails the build when a project
lacks a row, or a cell lacks its source or its date. To refresh a cell, re-open
its source, change the value if it moved, and set the date to that day.

## Considered and not listed {#not-listed}

- **ReTeX** is a machine-learning model that turns images into LaTeX, judged by
  tectonic; it is not a typesetting engine, and it publishes no code, model or
  licence.
- **LuaMetaTeX** and **TeXpresso** (a modified XeTeX for live preview) were
  opened, but their pages give too little to fill the rows.
- **pTeX**, **e-TeX**, **HiTeX**, **NTS**, **ExTeX** and **Patoline** were not
  opened, so they are left out rather than filled with guesses.
