package tls

// ErrRealityVerification exports the error a REALITY client handshake fails
// with when the server's certificate does not verify, so that transports
// (XHTTP) can recognize it with errors.Is. podkop-engine defines it in its
// fingerprint-fallback patch (0414); stable sing-box already has the error,
// unexported.
var ErrRealityVerification = errRealityVerificationFailed
