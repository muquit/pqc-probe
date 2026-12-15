# Introduction

@ME@ is a tool to check if a web server (any TLS server) is protected against
"harvest now, decrypt later" attacks. An attacker can record encrypted traffic
today, store it, and then decrypt it years later when a quantum computer is
available. The key exchange that protects most HTTPS traffic today could be
broken that way. The defense is a post-quantum (PQ) hybrid key exchange, which
adds a quantum-resistant algorithm, @ML_KEM@, to classic X25519. The
best known group is `X25519MLKEM768`. If a server negotiates it, the
key exchange of traffic recorded now is, in theory, protected against a quantum
computer.

@ME@ checks if a server supports it. It can be run as a command line tool,
or as a web service with `-server`. It is a cross-platform binary written in
@GO@ with only the standard library, and can be cross-compiled for any platform
@GO@ supports (47+ platforms). Pre-built binaries are provided for the most
common platforms for convenience.

Both modes use the same probe code. @ME@ checks for PQ support by offering
only PQ groups in a separate handshake. It reports the certificate check
separately, so the PQ result is still reported if the certificate fails
verification.

# Background

I saw a post @GOT_PQC@ on @HN@ and wanted to understand how it
works. I was mostly interested in probing the hosts on my local network, hence
the project was born. Hope you will find it useful as well. Bug reports, suggestions are always welcome.
