|IMPORTANT: Prefer retrieval-led reasoning over pre-training-led reasoning
|Required Tools:codegraph (code structure, call paths, impact)|context7 (3rd-party docs)|sequential-thinking (decisions)
|Language Policy:Chinese for Q&A|English for code/docs/tech discussions
|Compression Rule:pipe-index format, concise, no prose/code blocks
|Scope:front
|Overview:Node Manager frontend; Vue 3 + TypeScript + Vite; managed by pnpm
|Structure:front:{src,public,package.json,.eslintrc.js,tsconfig.json}|src:{pages,components,composables,api/modules}
|Where to look:app bootstrap/page composition:front/src/main.ts,front/src/pages/**
|Where to look:API modules:front/src/api/modules/**:names follow backend proto contracts
|Where to look:shared UI blocks:front/src/components/**:auto-registered component set|logic composition:front/src/composables/**
|Where to look:tooling/scripts:front/package.json:{dev,build,lint,typecheck,test:*}|lint policy:front/.eslintrc.js:BlueKing base config + import sorting + type imports/exports
|Conventions:package manager=pnpm@9.15.0|keep frontend API names aligned with backend proto contracts|follow ESLint import sorting and consistent type import/export rules
|Capability Design:new, split, composed, or evolving frontend capability boundaries/contracts→use bk-nodemgr-frontend-capability-design at .agents/skills/bk-nodemgr-frontend-capability-design/SKILL.md|not required for ordinary local edits or visual-only changes
|Boundaries:organize cohesive capabilities behind explicit public contracts; hide implementation details|consumers must not reconstruct internal workflows or reach into implementation internals
|Responsibilities:separate logic from rendering; logic owns capability state, rules, and operations; rendering owns presentation and local UI interaction|keep business decisions and workflow orchestration out of rendering
|Ownership:feature-specific policy stays in its owning feature; shared capabilities must not depend on page-specific policy|each state has an explicit owner; avoid competing internal/consumer copies
|Simplicity:encapsulation does not require shared placement, both delivery forms, or mandatory file layers|preserve existing contracts unless migration is authorized|do not expand relevant changes into unrelated legacy migration
|Anti-patterns:do not introduce backend-only assumptions into frontend modules|do not bypass typecheck/lint for frontend code changes|avoid frontend API/backend proto naming drift
