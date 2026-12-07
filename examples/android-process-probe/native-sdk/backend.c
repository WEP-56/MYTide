// ABI fixture, not a service signing algorithm. A loaded SDK calls its adapter.
extern int mytide_probe_adapter_callback(int);
extern int probe_sdk_offset(void);
int probe_sdk_request(int input) { return mytide_probe_adapter_callback(input) + probe_sdk_offset(); }
