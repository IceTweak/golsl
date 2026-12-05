# Security and troubleshooting

## Network boundary

Use trusted LSL publishers on a private network or suitably configured VPN. LSL discovery uses UDP multicast, broadcast, or unicast. Samples travel over TCP and clock offsets use UDP. The usual discovery and service ports are UDP 16571 and TCP/UDP 16572–16603. Check your actual liblsl config before changing a firewall. LSL transport is unencrypted and a matching source ID is an identifier rather than an authenticated identity. [LSL network configuration](https://labstreaminglayer.readthedocs.io/info/network-connectivity.html)

HTTP and WebSocket listen on loopback by default. Changing `-listen` affects the web listener. LSL discovery and data use their own sockets. The bridge has no built-in TLS or authentication. Gorilla checks the WebSocket browser `Origin` host against the request host when present. Use a private authenticated TLS reverse proxy for remote web access, retain the origin check and WebSocket upgrade, and restrict direct access to the backend. Keep sensitive data and identifying metadata out of untrusted environments. Follow the [security policy](https://github.com/IceTweak/golsl/blob/main/SECURITY.md) for private reports.

## Diagnose a failed run

| Symptom | Check |
| --- | --- |
| `lsl_c.h` missing or linker cannot find liblsl | Follow [installation](install.md). Confirm cgo is enabled and the headers, compiler and library match the target architecture. |
| Runtime loader cannot find liblsl | On macOS inspect `otool -L bin/golsl` and the framework in the original checkout. On Linux inspect `ldd bin/golsl` and the shared library path. |
| Discovery times out | Confirm the outlet is running and the selector matches exactly. Try `demo` locally. Check firewall rules, VPN, multicast handling and subnet boundaries. Across networks, liblsl can use configured known peers if routing and firewall rules permit them. |
| Discovery fails on macOS | macOS 15 or later may require Local Network permission for an IDE or other app launching golsl. If prompted, allow it, or check **System Settings → Privacy & Security → Local Network** for that app. Apple automatically allows command-line tools run from Terminal or SSH. Try Terminal to isolate launcher permissions. Full Disk Access is unnecessary. |
| Multiple matches | Change the publisher's `source_id` or stop duplicates. |
| Port already in use | Change `-listen`, for example to `127.0.0.1:8081`. |
| HTTP responds but charts stall | `/healthz` checks HTTP reachability. Inspect publisher output, bridge logs, and WebSocket messages. Restart the bridge after a source exits or reports invalid samples. |
| Activity looks irregular | Compare timestamps and nominal versus estimated rate, then check producer scheduling and network loss. The dashboard displays a preview of each window. |

[Apple local network privacy](https://developer.apple.com/documentation/technotes/tn3179-understanding-local-network-privacy) explains permission behavior and host attribution.
