---
name: bk-nodemgr-frontend-capability-design
description: Use when designing, implementing, splitting, composing, or evolving frontend capability boundaries in bk-nodemgr, especially logic-only or logic-with-rendering delivery, public contracts, state ownership, dependencies, assembly, or changes spanning a capability and its consumers. Not for ordinary local edits, visual aesthetics, styling, or rendering techniques alone.
---

# Frontend Capability Design

## Purpose

Build capabilities that callers can use without reconstructing their implementation. Use abstraction to connect layers, encapsulation to isolate changes, and consistent conventions to make both local and end-to-end changes understandable.

This is the frontend counterpart of `bk-nodemgr-pkg-design`, not a general frontend design or visual design skill. Success is not a tidy directory or the fewest changed files. Implementation changes should stay local where possible; necessary contract changes should have a discoverable, complete impact path.

## Start From the Consumer and Local Evidence

1. Identify the real consumers, required outcome, inputs, outputs, and current behavior. State the capability without tying it to its first page or implementation mechanism.
2. Inspect applicable root and scoped rules, actual callers and assembly, and 2-3 comparable implementations in the same responsibility area. Use codegraph for code relationships and inspect framework documentation when implementation depends on framework APIs.
3. Distinguish mandatory rules from legacy examples. Preserve established names, contracts, and organization unless their migration is authorized. Report missing examples or conflicting evidence rather than treating current mixed responsibilities as the target architecture.
4. Keep discovery proportional. A local styling or rendering-only change does not need this capability-design workflow. Do not turn a bounded requirement into a platform or a repository-wide migration.

## Workflow

### 1. Name the capability and its boundary

Write one sentence describing the provided outcome and one describing what remains with consumers. A capability may own a business domain; independence does not require business-free utilities. Feature-specific policy stays in the owning feature, even when it composes a shared capability.

Separate capability from delivery. Editing an area does not inherently require a dialog or a page-specific post-save route. A feature capability can legitimately own navigation if navigation is part of its promised outcome; do not put that policy inside shared editing logic merely because its first consumer needs it.

Encapsulation is a public boundary, not a third sequential layer after logic and rendering. A capability can be feature-local; reuse does not automatically justify moving it to a shared directory.

### 2. Choose the required delivery form

| Form                 | Provided capability                                 | Consumer responsibility                                                        |
| -------------------- | --------------------------------------------------- | ------------------------------------------------------------------------------ |
| Logic-only           | State, rules, operations, and workflow without a UI | Organize rendering and handle outcomes outside the capability's responsibility |
| Logic-with-rendering | Logic and its UI behind one public contract         | Supply declared inputs and handle declared outcomes without managing internals |

Logic-only does not mean pure functions or no side effects: it may load data, submit changes, and manage lifecycle-bound state. These forms describe delivery, not two mandatory public APIs or two implementations of an identical signature.

When both forms are needed, compose the same logic in the rendered form instead of duplicating rules and operations. A rendered-only capability may keep its logic private. Do not publish a logic-only entry without a consumer need. Pure presentation components remain valid building blocks; do not add business logic just to fit this classification.

### 3. Define the contract before its implementation

Provide a cohesive, unified entrypoint exposing only consumer-required inputs, operations, state, and outcomes. Follow existing frontend names and public type conventions; do not transplant Go `IHandler`/`Handler` naming or require a new class/interface hierarchy.

Specify relevant behavioral semantics, not just types:

- Which inputs identify the target, scope, or initial values? Which are invalid?
- Who owns each state, and who may update it? Does an input initialize a draft or remain authoritative throughout editing? When is a confirmed value committed?
- What distinguishes loading, absence, failure, cancellation, and successful completion? If partial completion exists, what does the result promise?
- What is returned or notified after an operation, and who owns subsequent refresh, close, or navigation decisions?
- What starts and ends an instance? Who cleans up requests, subscriptions, or timers when present? Can an obsolete result still update the active state?
- Which dependencies, mutations, ordering, or side effects are part of the promise?

Specify only semantics relevant to the task. Preserve instance isolation unless sharing is explicitly required. Do not expose all writable internals, request clients, or child component handles and make callers perform the promised operation themselves. A public contract does not require a dedicated interface file or an extra forwarding wrapper.

### 4. Hide details and connect dependencies explicitly

Logic owns capability state, business rules, and operations. Rendering owns presentation, local UI interaction, and forwarding user intent. Presentation calculations are legitimate; business decisions and workflow orchestration do not become rendering concerns because they are written near a template.

Connect implementation, consumer, and assembly visibly: the implementation fulfills the declared contract; consumers depend on the smallest capability they require; the appropriate construction/composition location selects and connects implementations. Existing direct imports and construction can be sufficient assembly. Required operations should be explicit dependencies, not discovered by inspecting internals or probing optional methods during an operation.

Keep existing API adapters and transport details in their owning modules. Add dependency contracts where they express a real consumer or isolation need, not mechanically for every function. No registry, DI framework, global singleton, or global store is required by this method.

Separate responsibilities without mandatory file scaffolding. Small implementations can stay together when the boundaries remain understandable; split files when responsibilities need independent navigation or change. Do not create empty `interfaces`, `factory`, or `options` layers for symmetry.

### 5. Choose the smallest justified extension

- **Implementation change:** preserve the contract and keep the change in its owning implementation.
- **Parallel implementation:** fulfill an existing contract with a genuinely required alternative mechanism.
- **Composition:** depend on an existing capability and add one coherent responsibility. Preserve the same outward contract only when result, failure, state ownership, and lifecycle semantics remain compatible.
- **Contract change:** prefer compatible additive extension for stable contracts. Feature approval alone does not authorize replacing signatures, inputs, event payloads, or result meaning. Obtain explicit approval for a necessary in-place migration and its compatibility scope, then update the affected chain under applicable rules.

Do not force incompatible behavior under one interface to avoid acknowledging a contract change. No second implementation or hypothetical consumer is needed to justify a real isolation boundary, and none should be invented as scaffolding.

### 6. Check locality, traceability, and behavior

Trace an actual operation through consumer, public contract, logic implementation, rendered delivery when present, delegated capabilities, and assembly. For a contract change, enumerate affected implementations, policy wrappers, compositions, and consumers with their actual symbols or paths; do not stop at "find references."

For example, adding partial-save results can affect the logic result, rendered completion event, a feature-policy wrapper, assembly, a custom-rendering page, and a parent that closes the dialog. Identify who interprets the result and makes each follow-up decision. Retain stable semantics or obtain migration approval before changing what existing consumers interpret as success.

Preserve unrelated names, behavior, and signatures. Run the affected frontend checks under project rules, including typechecking and linting for code changes, and verify requirement-grounded behavior through the requested surface. Use meaningful existing checks; follow the repository's test-delivery policy instead of inventing a new test framework.

Type compatibility does not establish correct state ownership, cleanup, cancellation, or completion behavior. Report what was checked and what remains unverified; do not claim visual verification from a typecheck or behavior verification from a declaration alone.

## Delivery

Keep the report proportional to the task:

- **Capability and boundary:** provided outcome and consumer responsibilities.
- **Contract and relationships:** delivery form, relevant semantics, implementations, dependencies, and assembly.
- **Change path:** what stays local and what must change together.
- **Conventions and departures:** evidence, approved deviations, and unresolved decisions.
- **Verification:** checks actually performed and remaining limits.

Do not generate a permanent architecture document for an ordinary implementation task.

## Avoid

| Temptation                                                       | Better decision                                                    |
| ---------------------------------------------------------------- | ------------------------------------------------------------------ |
| Treat every component as a shared capability                     | Choose ownership from actual consumers and policy responsibility   |
| Publish both delivery forms for completeness                     | Expose only the forms consumers need                               |
| Copy saving logic into the dialog and custom page                | Compose the same logic with independent state per intended session |
| Keep competing caller and internal copies of authoritative state | Declare initialization, mutation, and commit ownership             |
| Export every internal operation as the unified entry             | Expose the smallest coherent consumer contract                     |
| Put first-page routing into shared logic                         | Keep page-specific policy in its owning feature                    |
| Add framework layers to imitate backend packages                 | Transfer capability principles, not Go syntax or file scaffolding  |
| Avoid necessary consumer changes by hiding new result semantics  | Use compatible extension or an explicitly approved migration       |

## Companion Boundaries

- `front/AGENTS.md` owns standing behavior rules and routes capability-boundary work here; this skill owns the repeatable design method.
- `bk-nodemgr-pkg-design` is the backend methodological reference, not a required Go workflow for frontend tasks.
- Visual aesthetics, layout styling, and rendering techniques belong to their own guidance. When a task also changes capability boundaries, apply both relevant areas without expanding this skill into a frontend umbrella.
- Backend API/proto changes remain subject to their own scoped contracts and skills. A frontend capability redesign does not authorize changing them.

## Evaluation

`evals/evals.json` covers shared logic with two delivery forms, rendered-only encapsulation without scaffolding, visual-only scope, and contract-change traceability. Scenarios are self-contained; store execution outputs and review artifacts outside the repository.
