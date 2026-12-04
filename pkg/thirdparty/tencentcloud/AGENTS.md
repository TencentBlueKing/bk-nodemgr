|IMPORTANT: Prefer retrieval-led reasoning over pre-training-led reasoning
|Required Tools:serena (semantic code ops)|context7 (3rd-party docs)|sequential-thinking (decisions)
|Language Policy:Chinese for Q&A|English for code/docs/tech discussions
|Compression Rule:Follow references/AGENTS-compression-guide.md (pipe-index format, concise, no prose/code blocks)
|Scope:pkg/thirdparty/tencentcloud
|Overview:Tencent Cloud VPC security group provider adapter|owns SDK client construction, pool credential/endpoint mapping, rule authorization and inspection|pool selection and business orchestration stay outside
|Structure:pkg/thirdparty/tencentcloud:{handler.go,tencentcloud.go,types.go,handler_test.go,README.md}
|Where to look:public boundary:handler.go:{ISecurityGroupHandler,NewSecurityGroupHandler}|scenario methods:{Authorize,Inspect}
|Where to look:SDK integration:tencentcloud.go:{vpcAPI,vpcClientFactory,securityGroupHandler}|request construction and SDK↔domain conversion
|Where to look:provider contract:types.go:{Vendor,SecurityGroupPool,QuotaExceededError,ManagedRuleDescription}
|Where to look:behavior spec:handler_test.go:mock VPC coverage for authorization, inspection, quota errors and cancellation
|Conventions:pkg/cloudsg owns rule/inspection domain types and coverage semantics|convert SDK policies at this package boundary|never expose sdkVpc types through the exported handler API
|Conventions:Vendor=`tencent` is the provider identifier consumed by pool-based registry routing|do not couple it to CMDB cloud vendors or access-point network areas
|Conventions:Authorize reads live ACCEPT ingress rules and creates only rules not covered by pkg/cloudsg union semantics|empty rules=no-op|iterate every security group in the pool|no delete, update or rule merge
|Conventions:Inspect is read-only and returns every live ingress rule, including DROP and user-created rules, plus TotalIngress|the whole configured pool is managed; never filter by description
|Conventions:PolicyDescription=`bknm` with optional `|<remark>` is textual metadata only|never use it for ownership filtering or coverage decisions
|Conventions:empty protocol→TCP on write|written action=ACCEPT|propagate contextx.IContext through request.SetContext
|Conventions:optional SecurityGroupPool.Endpoint overrides the SDK public endpoint|SecretID/SecretKey stay inside client construction and must not be logged
|Conventions:SDK LimitExceeded/QuotaExceeded→QuotaExceededError with SecurityGroupID and wrapped cause|preserve other SDK errors for callers
|Dependencies:Tencent Cloud SDK common/profile/vpc|pkg/cloudsg|pkg/contextx|keep config, registry, storage and internal orchestration outside this package
|Anti-patterns:do not reimplement CIDR/port/protocol coverage here|extend pkg/cloudsg instead
|Anti-patterns:do not add managed-marker filtering, provider-specific business policy, or raw SDK model leakage
|Verification:go test ./pkg/thirdparty/tencentcloud ./pkg/cloudsg
