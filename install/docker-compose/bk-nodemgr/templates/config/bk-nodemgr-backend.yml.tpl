# runMode debug/release.
runMode: debug

# tenantMode single/multiple.
tenantMode: single

# Product user Wiki links. Supported modes: github (default), application.
wiki:
  mode: github
  github:
    repositoryURL: https://github.com/TencentBlueKing/bk-nodemgr
  application:
    prefixURL: ""

# SSH algorithm policy. false allows only secure algorithms; true allows all algorithms, including insecure ones.
sshx:
  allowInsecureAlgorithms: false

# infoServer defines self info http server settings.
infoServer:
  # listening IP and Port.
  bindIP: __BK_NODEMGR_BACKEND_INFO_BIND_IP__
  port: __BK_NODEMGR_BACKEND_INFO_PORT__

  # advertiseIP advertise ip for external access.
  advertiseIPV4: __BK_NODEMGR_ADVERTISE_IPV4__
  traceServiceName: "backend-server-info"
  traceSampleRate: 0

# adminServer defines self admin http server settings.
adminServer:
  # listening IP and Port.
  bindIP: 127.0.0.1
  port: __BK_NODEMGR_BACKEND_ADMIN_PORT__

  # advertiseIP advertise ip for external access.
  advertiseIPV4: __BK_NODEMGR_ADVERTISE_IPV4__

  # defines the authentication mode, currently only rest-server and none is supported.
  authIdentity: __BK_NODEMGR_BACKEND_ADMIN_AUTH_IDENTITY__
  traceServiceName: "backend-server-admin"
  traceSampleRate: 0

  # defines the JWT server configuration for authentication
  jwtServerConfig:
    # JWT encryption type: symmetric or asymmetric
    cryptoType: symmetric
    # symmetric key for JWT HMAC algorithms (HS256, HS384, HS512)
    symmetricKey: "__BK_NODEMGR_BACKEND_ADMINSERVER_JWT_SYMMETRIC_KEY__"

# basicServer defines self basic http server settings.
basicServer:
  # listening IP and Port.
  bindIP: 0.0.0.0
  port: __BK_NODEMGR_BACKEND_BASIC_PORT__

  # advertiseIP advertise ip for external access.
  advertiseIPV4: __BK_NODEMGR_ADVERTISE_IPV4__

  # defines the authentication mode, currently only api-gateway and none is supported.
  authIdentity: __BK_NODEMGR_BACKEND_BASIC_AUTH_IDENTITY__
  traceServiceName: "backend-server-basic"
  traceSampleRate: 0

  # defines the JWT server configuration for authentication
  jwtServerConfig:
    # JWT encryption type: symmetric or asymmetric
    cryptoType: asymmetric
    # public key in PEM format for JWT RSA/ECDSA algorithms (RS256, ES256, etc.)
    publicKeyPem: "__BK_NODEMGR_BACKEND_BASICSERVER_JWT_PUBLIC_KEY_PEM__"

# callbackServer defines self callback http server settings.
callbackServer:
  # listening IP and Port.
  bindIP: 0.0.0.0
  port: __BK_NODEMGR_BACKEND_CALLBACK_PORT__

  # advertiseIP advertise ip for external access.
  advertiseIPV4: __BK_NODEMGR_ADVERTISE_IPV4__
  traceServiceName: "backend-server-callback"
  traceSampleRate: 0

# proxyServer defines self proxy http server settings.
proxyServer:
  # listening IP and Port.
  bindIP: 0.0.0.0
  port: __BK_NODEMGR_BACKEND_PROXY_PORT__

  # advertiseIP advertise ip for external access.
  advertiseIPV4: __BK_NODEMGR_ADVERTISE_IPV4__
  traceServiceName: "backend-server-proxy"
  traceSampleRate: 0

jinja2xServer:
  bindIP: 127.0.0.1
  port: __BK_NODEMGR_BACKEND_JINJA2X_SERVER_PORT__
  traceServiceName: "backend-server-jinja2x"
  traceSampleRate: 0

jinja2x:
  portRange:
    start: __BK_NODEMGR_BACKEND_RENDER_JINJA2X_PORT_RANGE_START__
    end: __BK_NODEMGR_BACKEND_RENDER_JINJA2X_PORT_RANGE_END__
  limits:
    maxTemplateSizeMB: 1
    maxRequestSizeMB: 16
    maxOutputSizeMB: 8
    maxNestedDepth: 32
    maxLoopIterations: 10000
    renderTimeoutSeconds: 60
  traceServiceName: "backend-client-jinja2x"
  traceSampleRate: 0

# workflow defines the backend workflow settings.
workflow:
  workerNum: __BK_NODEMGR_BACKEND_WORKFLOW_WORKER_NUM__
  traceServiceName: "workflow"
  traceSampleRate: 0

# system defines the gse environs and edition.
system:
  env: __BK_NODEMGR_BACKEND_SYSTEM_ENV__
  edition: __BK_NODEMGR_BACKEND_SYSTEM_EDITION__

# gseDeployConfs defines the gse deploy related settings.
gseDeployConfs:
  - generation: 2
    osType: "linux"
    baseWorkDir: "/tmp/bknm/"
    baseDeployDir: "/usr/local/"
    manualScriptPath: "/bk-nodemgr/script/manual/linux/install.sh"
    custom:
      # Global Linux Proxy network settings. Empty IPs and zero ports use the built-in defaults below.
      # These values override the ones shipped in the Proxy release package env file.
      # Restart backend after changes; existing Proxy nodes also require reconfig.
      dataAgentBindIP: "::"
      dataAgentBindPort: 28625
      fileAgentBindIP: "::"
      fileAgentBindPort: 28925
      fileAgentBindPortV1: 58925
      proxyBindIP: "::"
      proxyBindPort: 28668
      fileBittorrentBindIP: "::"
      fileBittorrentBindPort: 10020
      fileBittorrentTrackerBindPort: 10030
      fileTopologyBindIP: "::"
      fileTopologyBindPort: 28930
      fileTopologyThriftBindPort: 58930
      fileMetricExporterBindPort: 29404
      dataMetricExporterBindPort: 29402
    pluginCustom:
      v2RunDir: ""
      v2DataDir: ""
      v3DataDir: ""
      pluginOverrides: {}
  - generation: 2
    osType: "windows"
    baseWorkDir: "c:\\tmp\\bknm\\"
    baseDeployDir: "c:\\"
    manualScriptPath: "/bk-nodemgr/script/manual/windows/install.bat"
    pluginCustom:
      v2RunDir: ""
      v2DataDir: ""
      v3DataDir: ""
      pluginOverrides: {}
  - generation: 2
    osType: "darwin"
    baseWorkDir: "/tmp/bknm/"
    baseDeployDir: "/usr/local/"
    manualScriptPath: "/bk-nodemgr/script/manual/darwin/install.sh"
    pluginCustom:
      v2RunDir: ""
      v2DataDir: ""
      v3DataDir: ""
      pluginOverrides: {}
  - generation: 2
    osType: "aix"
    baseWorkDir: "/tmp/bknm/"
    baseDeployDir: "/usr/local/"
    manualScriptPath: "/bk-nodemgr/script/manual/aix/install.ksh"
    pluginCustom:
      v2RunDir: ""
      v2DataDir: ""
      v3DataDir: ""
      pluginOverrides: {}

# cryptoType: symmetric crypto suite for sensitive data, CLASSIC(AES-GCM) or SHANGMI(SM4-GCM, GM).
# Only one suite is enabled globally; after switching, previously stored temporary
# credentials become invalid and must be re-entered at install time (no migration):
# see docs/developer/credential-encryption-contract.md
cryptoType: "__BK_NODEMGR_BACKEND_CRYPTO_TYPE__"

# encryptKey: define the key used to encrypt the sensitive data.
encryptKey: "__BK_NODEMGR_BACKEND_ENCRYPT_KEY__"

# installerFileGroup settings.
installerFileGroup:
  fullPath: /bk-nodemgr/file/tools

# defines the access settings.
access:
  virtualUser: "__BK_NODEMGR_VIRTUAL_USER__"

# defines the CMDB (bk-apigw) related settings.
cmdb:
  supplierAccount: "0"
  endpoints:
    - "__BK_NODEMGR_CMDB_ENDPOINT__"
  appCode: __BK_NODEMGR_APPCODE__
  appSecret: __BK_NODEMGR_APPSECRET__
  user: admin
  authMode: "un"
  traceServiceName: "backend-client-cmdb"
  traceSampleRate: 0

# defines the UserManager (bk-apigw) related settings.
userManager:
  # Enable only on BlueKing platform 7.2; keep all three services in sync.
  # BlueKing 7.3 requires lookup in both single and multiple tenant modes.
  useLegacyUsername: false
  supplierAccount: "0"
  endpoints:
    - "__BK_NODEMGR_USER_MANAGER_ENDPOINT__"
  appCode: __BK_NODEMGR_APPCODE__
  appSecret: __BK_NODEMGR_APPSECRET__
  user: admin
  authMode: "un"
  traceServiceName: "backend-client-usermanager"
  traceSampleRate: 0

# defines the GSE (bk-apigw) related settings.
gse:
  # endpoints is a seed list of host:port addresses of esb nodes.
  endpoints:
    - "__BK_NODEMGR_GSE_ENDPOINT__"
  appCode: __BK_NODEMGR_APPCODE__
  appSecret: __BK_NODEMGR_APPSECRET__
  user: admin
  authMode: "un"
  pluginSlotID: __BK_NODEMGR_PLUGIN_SLOT_ID__
  pluginSlotToken: __BK_NODEMGR_PLUGIN_SLOT_TOKEN__
  traceServiceName: "backend-client-gse"
  traceSampleRate: 0

# log settings.
log:
  dir: /bk-nodemgr/log/
  level: __BK_NODEMGR_BACKEND_LOG_LEVEL__
  maxNum: 10
  maxSizeMB: 200

# file settings.
file:
  traceServiceName: "backend-client-file"
  traceSampleRate: 0
  # defines the JWT client configuration for file service
  jwtClientConfig:
    # JWT encryption type: symmetric or asymmetric
    cryptoType: symmetric
    # symmetric key for JWT HMAC algorithms (HS256, HS384, HS512)
    symmetricKey: "__BK_NODEMGR_FILE_BASICSERVER_JWT_SYMMETRIC_KEY__"
    # token expiration duration (e.g., 1h, 24h)
    tokenExpirationHour: 24

# etcd settings.
etcd:
  endpoints:
    - __BK_NODEMGR_ADVERTISE_IPV4__:__BK_NODEMGR_ETCD_PORT__
  username: root
  password: __BK_NODEMGR_ETCD_PASSWORD__

# mongodb settings.
mongodb:
  appName: __BK_NODEMGR_MONGODB_APPNAME__-backend
  hosts:
    - __BK_NODEMGR_ADVERTISE_IPV4__:__BK_NODEMGR_MONGODB_PORT__
  username: root
  password: __BK_NODEMGR_MONGODB_PASSWORD__
  authSource: admin
  authMechanism: SCRAM-SHA-256
  database: bk_nodemgr
  traceServiceName: "bk_nodemgr_mongo"
  traceSampleRate: 0

# redis settings.
# type: standalone, sentinel, cluster
redis:
  type: __BK_NODEMGR_REDIS_TYPE__
  addrs:
    - "__BK_NODEMGR_ADVERTISE_IPV4__:__BK_NODEMGR_REDIS_PORT__"
  password: __BK_NODEMGR_REDIS_PASSWORD__
  db: 0
  # masterName is required for sentinel mode
  # masterName: mymaster
  # sentinelPassword: "" # Set when the Sentinel endpoints require authentication.

# tracing settings.
tracing:
  exporterType: "stdout"
  otlpEndpoint: ""
  otlpProtocol: "grpc"
  otlpInsecure: false
  otlpHeaders: {}
  globalService:
    traceServiceName: "backend"
    traceSampleRate: 0
