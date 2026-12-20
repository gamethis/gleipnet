# All-fields set

Together with `testdata/configs/device-all-options.yaml`, these files write
every field the schema has at least once. `TestACCCFG000` (ADR-0016) fails if
a schema field appears in none of them, or if any file has a schema (CV1xxx)
or platform-feature (CV3002) issue. Add a field to the schema, add it here.

Values are illustrative and use RFC 1918 / RFC 5737 addresses and private ASNs.
Secrets are references only.
