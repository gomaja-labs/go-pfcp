# TS 29.244 V20.2.0 catalogue

`ts29244-v20.2.0.json` is the validated catalogue extracted from 3GPP TS
29.244 V20.2.0 (2026-12). Its SHA-256 digest is
`79b34fab7b3d4a7c108012360b0eec15948612a52a5de324c0534d936f0505cf`.

The local source archive is `29244-k20.zip`. Both input digests were checked
before extraction. Two independent runs produced byte-identical JSON.

| Input | SHA-256 |
| --- | --- |
| Archive | `790a23172b9e828157f92f98f8d0c59b101ef65d17058903d4d3225d717bc54b` |
| `29244-k20.docx` | `9bee68246c14ff52cf7c08c1d34e627a72f5d6f95500a9eb934a703ca50902ce` |

The DOCX and specification text are not distributed in this repository.
`go-surface.json` pins existing names at revision
`2fbe893b27b0ccc38232a1312300fa7ebdb6411b`, including source hashes. It is a
naming input, not current-checkout validation. Extraction does not inspect its
own generated output to decide names.

From the repository root:

```sh
go run ./internal/cmd/pfcpspec -docx /path/to/29244-k20.docx -output /tmp/catalogue.json
cmp internal/spec/ts29244-v20.2.0.json /tmp/catalogue.json
go test ./internal/spec ./internal/cmd/pfcpspec ./internal/cmd/pfcpgen -count=1
go generate ./...
git diff --exit-code
```

The Go extractor uses only the standard library. It checks the DOCX hash,
retains logical cells independently of expanded grid coordinates, inherits
vertical merges by column, expands incorporated tables and records list evidence.
Committed-catalogue tests require no DOCX, network access or Python.

For a new specification version, first verify the newest publication against
the archive listing and retain download hashes. Update the extractor's pinned
input identities and document metadata, then review every changed table header,
registry allocation, child reference, repetition excerpt and contextual variant.
Capture intentional naming changes separately from numeric identity changes.
Regenerate to a new versioned JSON file and compare the complete diff before
updating the embedded catalogue filename and generator provenance banner.
Update the census assertions and run the extractor, generator and library gates.
A new hash by itself is not acceptance of changed wire semantics.

## Interpretation decisions

The catalogue retains conflicting source references for provenance.

- Defining table headers determine numeric identity where the registry conflicts:
  detection parameters are 255 (Table 7.5.2.2-5), forwarding parameters are 270
  (Table 7.5.2.3-4), Update SRR is 213 (Table 7.5.4.20-1), Session Report is 214
  (Tables 7.5.7.3-1 and 7.5.8.6-1), and MoQ Information is 386 (Table 7.5.3.1-6).
- The blank IE Type cell for Ethernet Inactivity Timer in Table 7.5.2.4-1 maps to
  146. The row name and clause 8.2.105 agree. V16.7.0 preserves that cell and the
  current Table 7.5.4.4-1 also identifies it. The JSON's historical confirmation
  note remains unchanged. This paragraph records the approved resolution.
- Session Report (214) and Direct Reporting Information (295) retain separate
  table contexts and child selections. The grouped-fields API uses one
  union struct per numeric type and documents each row's context.
- Same-type rows share one slice field, including the FQ-CSID roles. This does
  not infer arbitrary multiplicity or remove interface-specific conditions.
  Other lists require the explicit bounded repetition evidence in the JSON.
- Current IE names and message fields are emitted from `go_name` and `go_field`.
  `existing_go_name` and `go-surface.json` retain the historical API record.
- Types 116 (reserved, clause 8.2.82 is Void), 273 (spare), and 381 (can be
  used) have no generated constants. A received IE of these types is retained
  as an unknown IE (clause 7.6.9).

Clause 6.3.5.3 prints two incorrect cross-references. PAPSRR is defined in
UP Function Features (clause 8.2.25, octet 16 bit 3), despite the reference
to clause 8.2.58. The printed “5.210” refers to clause 5.2.10. Partial
acceptance of Session Report Requests follows Tables 7.5.9.1-1 and 7.5.9.3-1.

Seven row-comment references are resolved against the actual child definitions:

| Parent | Row | Printed reference | Actual child table |
| --- | --- | --- | --- |
| 7.5.4.1-1 | Remove PDR | 7.5.4-6 | 7.5.4.6-1 |
| 7.5.4.1-1 | Remove FAR | 7.5.4-7 | 7.5.4.7-1 |
| 7.5.4.1-1 | Remove URR | 7.5.4-8 | 7.5.4.8-1 |
| 7.5.4.1-1 | Remove QER | 7.5.4-9 | 7.5.4.9-1 |
| 7.5.4.1-1 | Remove SRR | 7.5.4-19 | 7.5.4.19-1 |
| 7.5.8.1-1 | Packet Rate Status Report | 7.5.7.1-1 | 7.5.7.1-2 |
| 7.5.4.20-1 | Traffic Parameter Measurement Control Information | 7.5.2.9-4 | 7.5.2.9-5 |

The catalogue contains 25 messages, 273 message rows, 123 grouped types across
125 tables, and 664 grouped rows. Of 937 rows, 927 are non-inherited, 202
have explicit repetition evidence and 28 share a type within one table.
It records presence and the union of interface marks. Applications evaluate
the full applicability predicates and per-flag conditions. The registry's
`fixed_octets` describes the fixed portion of an extendable IE. Grouped
children have no additional prefix.
