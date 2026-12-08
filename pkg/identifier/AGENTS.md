|IMPORTANT: Prefer retrieval-led reasoning over pre-training-led reasoning
|Required Tools:codegraph (code structure, call paths, impact)|context7 (3rd-party docs)|sequential-thinking (decisions)
|Language Policy:Chinese for Q&A|English for code/docs/tech discussions
|Compression Rule:Follow references/AGENTS-compression-guide.md (pipe-index format, concise, no prose/code blocks)
|Scope:pkg/identifier
|Overview:Shared, business-agnostic runtime identifier generator and format validator; produces recognizable scene-tagged identifiers for logs and cross-service flows
|Boundary:pkg/identifier owns tag definitions, identifier formatting, and syntactic validation|callers own business semantics, business validation, persistence, and lifecycle|internal/* owns service orchestration
|Structure:pkg/identifier:{identifier.go,identifier_test.go,README.md,AGENTS.md}
|Where to look:identifier format:identifier.go:{generateID,tagRequestID,tagMessageID,tagWorkflowID,tagTriggerID,tagOperationID,tagOperationInstanceID,tagActionInstanceID,tagServiceID,tagUploadID,tagExportID}
|Where to look:public API:identifier.go:{Gen*ID,IsValid*ID}
|Where to look:package intent:README.md:{design intent,function boundary,design considerations}
|Where to look:test coverage:identifier_test.go:{TestGenID,TestIsValidID,TestIsValidMessageID}
|Conventions:all identifiers use tag:32-character hyphenless UUID|keep tags lowercase, concise, scene-distinct, and human-recognizable in logs
|Conventions:add an ID kind only after confirming no existing generator has the same domain meaning|add dedicated Gen*ID and IsValid*ID public functions with English godoc comments|reuse generateID and isValidID rather than formatting or validating UUIDs at callers
|Conventions:keep generation stateless, deterministic in format, and free from context, persistence, network, or service-specific dependencies
|Anti-patterns:no ID-related business policy, business validation, or lifecycle management in pkg/identifier|no direct UUID/tag concatenation outside this package|no overloaded tag for distinct business scenes|no speculative tags, generators, or validators without an actual flow
|Verification:go test ./pkg/identifier
