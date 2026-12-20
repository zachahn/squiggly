# ≈ Squiggly ≈

Squiggly is an interactive MCP for refining Claude's prose through collaboration with another agent. The primary agent can provide feedback to the rewriting agent so that no detail is lost.

It works pretty well with Gemma 4 31B. I'm curious what you use, and what prompt works well for you (it's all configurable). Let me know in the Discussions!

## ~ Installation ~

Run this to install it:

    echo "install location: $(go env GOPATH)/bin/squiggly"
    go install github.com/zachahn/squiggly@latest
    claude mcp add squiggly --scope user -- "$(go env GOPATH)/bin/squiggly" mcp

You'll need to configure Squiggly to connect to an LLM.

    squiggly init

## ~ Squiggly Results: Does It Work? Does It Do Things? Let's Find Out! ~

> **Before:** List under Needs Escalation only findings that require a decision from the user; drop findings that are merely unverified.
>
> **After:** Under Needs Escalation, list only findings requiring a user decision; omit merely unverified findings.

> **Before:** Additional instructions for this session were provided with the request and follow below. They apply in addition to the rewriting instructions above.
>
> **After:** The following session instructions provided with the request supplement the rewriting instructions above.

> **Before:** The certificate proves nothing. The login proves each side to the other, bound to the TLS connection (§4.2), so nothing about the certificate needs to be stored, renewed, or trusted.
>
> **After:** The certificate provides no authentication; instead, both parties are authenticated during login, which is bound to the TLS connection (§4.2). Consequently, the certificate does not need to be stored, renewed, or trusted.

> **Before:**
> You are reviewing a code change in Coterminous, a terminal emulator written mostly in Swift. A server (CoterminousServer, CoterminousServerCore, CoterminousSpawn, Linux) owns PTYs and shell processes. Mac and iOS clients (CoterminousMac, CoterminousiOS, with shared code in CoterminousKit) connect to the server over a binary wire protocol: a Unix socket for the Mac, TCP with TLS for iOS.
>
> Your only focus is TIME-OF-CHECK TO TIME-OF-USE (TOCTOU) bugs: a condition is checked, something can change it, and the code then acts as if the check still holds. Other reviewers cover every other topic. Ignore everything outside your focus.
>
> **After:**
> You are reviewing code for Coterminous, a Swift-based terminal emulator. The server (CoterminousServer, CoterminousServerCore, CoterminousSpawn, Linux) manages PTYs and shell processes. Mac and iOS clients (CoterminousMac, CoterminousiOS, with shared code in CoterminousKit) connect via a binary wire protocol (Unix sockets for Mac; TCP with TLS for iOS).
>
> Your only focus is TIME-OF-CHECK TO TIME-OF-USE (TOCTOU) bugs: a condition is checked, something can change it, and the code then acts as if the check still holds. Other reviewers cover every other topic, so ignore everything outside this focus.

I wouldn't say it's perfect, but it's definitely better.

## ~ License ~

Copyright (c) 2026 Zach Ahn
AGPL 3.0
