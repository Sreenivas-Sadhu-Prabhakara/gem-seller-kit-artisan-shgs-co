# GeM Seller Kit for Artisan SHGs & Co-ops

A free, offline seller kit for handicraft and handloom self-help groups, cooperatives and producer companies selling to government buyers on the **Government e-Marketplace (GeM)**. Part of **Open MSME**, open-source tools for micro and small businesses in India and the Philippines: <https://sreenivas-sadhu-prabhakara.github.io/openmsme/>.

One Go binary, standard library only. It serves a small web interface on `127.0.0.1` and keeps everything in one local JSON file. It makes no outbound network call and has no link to GeM.

## What it does

- **Catalog builder.** Copy a GeM category exactly as GeM shows it (name, each specification parameter as text, number with unit, or a choice from GeM's list, and whether it is mandatory). Every product filed under it is checked: missing mandatory values, numbers with a comma or the wrong unit, choices GeM does not allow (with the look-alike it probably meant), offer above MRP, HSN not 4/6/8 digits, no origin or local content. A product is *ready* only when nothing blocks. Changing a category shows which products it would leave incomplete before saving. A working sheet prints and downloads as CSV.
  **No GeM category or specification list ships with the tool**: they could not be sourced for this release, and a wrong list that looked official would be worse than an empty one. A category with no parameters can never make a product ready.
- **Eligibility map.** From the group's answers and, optionally, one bid, each purchase preference with every condition marked *met*, *not met* or *unanswered*, the certificate it needs, and the rule behind it. Unanswered is never met. Rules without an official source are marked *unverified* and the map is stamped DRAFT. It never says "eligible".
- **Bid watchlist.** Bid end in IST, time left, status, and a *missed* flag at the top for a bid whose end passed while still being prepared. Every end-time or status change goes into an append-only history with the time it was recorded. Shows the GeM transaction charge if won and, for a CPSE buyer, its TReDS settlement duty. Bid numbers and categories typed two ways (`GEM/2026/B/1` and `gem 2026 b 1`) are recognised as one.

## Who it's for

Handicraft and handloom SHGs, cooperatives and producer companies, and the NRLM / DAY-NULM mentors who help them get onto GeM.

## The rules it implements

| Rule | What the tool does with it | Source | Checked |
| --- | --- | --- | --- |
| Udyam classification, S.O. 1364(E) of 21 March 2025 (from 1 April 2025): micro ≤ Rs 2.5 cr investment and ≤ Rs 10 cr turnover; small ≤ Rs 25 cr / Rs 100 cr; medium ≤ Rs 125 cr / Rs 500 cr; exports excluded; registration free | Composite test, higher class wins, exports subtracted; medium gets no PPP benefit; no-fee notice | <https://udyamregistration.gov.in/> | 2026-12-22 (law check) |
| Udyam Assist certificate (informal micro units): at par with Udyam registration for priority-sector lending only, S.O. 1296(E) of 20 March 2023 | Not offered as a route to the procurement benefits; the Udyam question asks for a Udyam Registration Certificate | RBI circular quoting it: <https://www.rbi.org.in/Scripts/NotificationUser.aspx?Id=12500&Mode=0> | 2026-12-29 |
| Public Procurement Policy for MSEs Order 2012, as amended by S.O. 5670(E), 8 Nov 2018: 25% yearly target, 4% SC/ST, 3% women | Shown as the buyer's yearly targets, never a reservation in a tender | Ministry of MSME FAQ, 27 Jan 2022, Q1, Q2, Q31 <https://www.dcmsme.gov.in/NewFAQs01022022.pdf> | 2026-12-29 |
| L1 + 15% price match: at least 25% of tendered value, whole order if indivisible, only when L1 is not an MSE; lowest MSE in band asked first | Exact integer test `own × 10000 ≤ L1 × 11500`; edge counts as within | FAQ Q8, Q21 | 2026-12-29 |
| Free tender sets, no EMD; performance guarantee still due; prior turnover/experience relaxation is the buyer's choice | EMD row | FAQ Q11, Q20, Q30 | 2026-12-29 |
| Traders, distributors, sole agents, works contracts excluded; JV/consortium excluded | Conditions on every PPP row | FAQ Q18, Q32, Q47–49 (O.M. 5/2(2)/2021-E/P&G/Policy, 2 Jul 2021) | 2026-12-29 |
| Binds central ministries, departments and CPSEs, not state buyers | Buyer-type condition | FAQ Q28, Q34 | 2026-12-29 |
| Benefit only for an item under an NIC code on the Udyam registration | Condition | FAQ Q29 | 2026-12-29 |
| SC/ST-owned: proprietor SC/ST; partnership or private company ≥ 51% SC/ST; status disclosed on Udyam | Test by business form; other forms read "unanswered" | FAQ Q22, Q36 | 2026-12-29 |
| GeM transaction charge: nil up to Rs 10 lakh, 0.30% of order value above, flat Rs 3 lakh above Rs 10 crore; no caution money | Charge helper; whole value above Rs 10 lakh | PIB, 28 Oct 2026 <https://www.pib.gov.in/PressReleasePage.aspx?PRID=2329780> | 2026-12-22 (law check), 2026-12-29 |
| TReDS: CPSEs must settle MSME invoices through TReDS (direction from 30 Jun 2026; s.15A MSMED Act from 15 Oct 2026); RXIL, M1xchange, Invoicemart, C2treds, DTX | Line on CPSE bids; others "no duty found" | <https://www.taxaj.com/learn/msmed-amendment-act-2026-in-force-15-october/> | 2026-12-22 (law check) |
| **Unverified:** women-owned MSE definition | Relies on the women status shown on Udyam; row marked unverified | not found | — |
| **Unverified:** Womaniya (women entrepreneurs and women SHGs; showcase, not a price preference) | Information row | <https://gem.gov.in/gem-exclusive> | 2026-12-29 |
| **Unverified:** GeM Startup Runway and DPIIT startup relaxations; sources disagree on whether DPIIT recognition is needed | Information row | <https://gem.gov.in/gem-exclusive>, <https://www.startupindia.gov.in/content/sih/en/public_procurement.html> | 2026-12-29 |

Every figure is in one file (`internal/gem/params.go`), editable under *Rules & figures*, and a changed figure is marked as the user's own. Every rule statement is in `internal/gem/rules.go`.

## Install and run

```sh
go build -o gem-seller-kit .
./gem-seller-kit -addr 127.0.0.1:8080 -data ./gem-seller-kit-artisan-shgs-co-data.json
# open http://127.0.0.1:8080
go test ./...
```

The data file is written atomically with mode 0600: readable by the user account that runs the tool and by anyone who can log in as it or copy the file. It holds the group's turnover, SC/ST and women status answers, its products and its bids. No Udyam number or other identity number is stored. An empty, cut-off or unreadable data file is refused at start, never opened as an empty kit.

## Scope and accuracy

- Does **not** connect to GeM, find bids, upload listings or submit bids.
- Does **not** decide eligibility. It shows which stated conditions your answers meet; the bid document and the buyer decide.
- The listing sheet is **this tool's own working layout**, not GeM's upload format (defined only in `internal/gem/listing.go`).
- The "common fields" of a product (HSN, MRP, offer price, unit, stock, origin, local content) are the tool's own working list, not GeM's published form.
- The GeM charge is worked on the value you give; the PIB release does not say whether that value includes GST.
- State government buyers: the central order does not bind them; their own state policy is not modelled.
- "Due soon" (72 hours by default) is the tool's own convention.

MIT licensed.
