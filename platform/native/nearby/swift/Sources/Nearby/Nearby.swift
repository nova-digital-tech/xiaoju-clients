import Foundation
import Network
import dnssd

// The implementation of package nearby on Apple's platforms.

func makeDiscovery() throws -> any Discovery { AppleDiscovery() }

final class AppleDiscovery: Discovery {
    func advertise(kind: String, name: String, port: Int, text: [String: String]) -> any Closer {
        let r = Registration(kind: kind, name: name, port: UInt16(port), text: NWTXTRecord(text).data)
        r.start()
        return NativeCloser { r.stop() }
    }

    func browse(kind: String, found: @escaping @Sendable ([[String: String]]) -> Void, denied: @escaping @Sendable () -> Void) -> any Closer {
        let browser = NWBrowser(for: .bonjourWithTXTRecord(type: kind, domain: nil), using: .tcp)
        browser.browseResultsChangedHandler = { results, _ in
            found(results.compactMap { result in
                guard case .bonjour(let text) = result.metadata else { return nil }
                return text.dictionary
            })
        }
        browser.stateUpdateHandler = { state in
            // The browser goes on by itself once the user allows it.
            if case .waiting(let error) = state, case .dns(let code) = error, code == kDNSServiceErr_PolicyDenied {
                denied()
            }
        }
        browser.start(queue: DispatchQueue(label: "nearby.browse"))
        return NativeCloser { browser.cancel() }
    }
}

/// Registration is a service announced by the system: NWListener would announce only
/// a port of its own. It tries again when refused, as while the system still asks the
/// user whether the app may use the local network.
private final class Registration: @unchecked Sendable {
    private let kind: String, name: String, port: UInt16, text: Data
    private let queue = DispatchQueue(label: "nearby.advertise") // owns ref and stopped
    private var ref: DNSServiceRef?
    private var stopped = false

    init(kind: String, name: String, port: UInt16, text: Data) {
        (self.kind, self.name, self.port, self.text) = (kind, name, port, text)
    }

    func start() { queue.async { self.register() } }

    /// Waits, so that no callback comes to a registration that is gone.
    func stop() {
        queue.sync {
            stopped = true
            release()
        }
    }

    private func release() {
        if let ref { DNSServiceRefDeallocate(ref) }
        ref = nil
    }

    private func register() {
        if stopped { return }
        let answer: DNSServiceRegisterReply = { _, _, error, _, _, _, context in
            if error != kDNSServiceErr_NoError {
                Unmanaged<Registration>.fromOpaque(context!).takeUnretainedValue().retry()
            }
        }
        let error = text.withUnsafeBytes {
            DNSServiceRegister(&ref, 0, 0, name, kind, nil, nil, port.bigEndian, UInt16($0.count), $0.baseAddress,
                               answer, Unmanaged.passUnretained(self).toOpaque())
        }
        if error != kDNSServiceErr_NoError || DNSServiceSetDispatchQueue(ref, queue) != kDNSServiceErr_NoError {
            retry()
        }
    }

    private func retry() {
        release()
        queue.asyncAfter(deadline: .now() + 3) { self.register() }
    }
}
