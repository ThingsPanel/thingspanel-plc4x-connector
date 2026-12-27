# Siemens S7 integration (existing PLC4X connector)

Source pinned at 82ecb06a57478bd283bfd240c8ddd6fad2c044df. Do not create a duplicate S7 plugin: the existing Apache-2.0 connector registers the PLC4Go S7 driver.

Recommended read-only service access configuration:
```json
{"connection_string":"s7://192.0.2.10?remote-rack=0&remote-slot=1&controller-type=S7_1200","poll_interval_seconds":10,"connect_timeout_seconds":8,"tags":[{"name":"counter","address":"%DB1:0:DINT","writable":false},{"name":"temperature","address":"%DB1:4:REAL","writable":false}]}
```

The addresses are illustrative; verify actual DB mapping, controller model and supported access mode using the vendor/PLC owner. Existing implementation uses S7 ISO-on-TCP and is not the same as a native PROFINET stack. First accept using read-only tags with valid data blocks on an isolated simulator; verify advancing timestamps and changed values, permissions, reconnect and stop collection after unbinding. Existing package is SDK v0.1.0, not current v1.1.0, and current installer signed catalog/UI need separate testing; do not claim installable/published S7 merely from documentation. Existing connector allows explicitly opted-in writes; this plan/test is restricted to configured read-only points.

Source: [PLC4X S7 docs](https://plc4x.apache.org/plc4x/latest/users/protocols/s7.html).
