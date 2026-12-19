---
title: "Comparison with other projects"
weight: 36
toc: inline
---

# Comparison with other projects {#comparison}

How go-tex compares with the other TeX engines, TeX ports and nearby
typesetters. Every cell carries the page it was read on and the day it was read;
**unknown** means that page was opened and says nothing on that row. It does not
mean "no".

The facts about go-tex come from [`go-tex/engine`](https://github.com/go-tex/engine)
at its latest release. Its limits are stated in the same table, and the
gaps it states are quoted from its README.

## Reference engines {#reference}

{{< comparison group="reference" >}}

## Reimplementations and ports {#ports}

{{< comparison group="ports" >}}

## LaTeX converters (not TeX engines) {#converters}

{{< comparison group="converters" >}}

## TeX compiled or translated for the browser {#browser}

{{< comparison group="browser" >}}

## Math only {#math}

{{< comparison group="math" >}}

## Typesetters that are not TeX {#nontex}

{{< comparison group="nontex" >}}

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

Every other project found is in the table. Where a source says nothing on a row
the cell reads **unknown**. **ExTeX** is listed with mostly unknown cells: its
primary site, extex.org, did not answer on 2026-12-18 (TLS error), so only
secondary pages could be read. The HiTeX author's site answered 403 on the same
day, so HiTeX rests on its CTAN page.
