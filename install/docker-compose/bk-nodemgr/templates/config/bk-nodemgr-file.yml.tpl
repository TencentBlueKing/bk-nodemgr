# runMode debug/release.
runMode: debug

# tenantMode single/multiple.
tenantMode: single

# infoServer defines self info http server settings.
infoServer:
  # listening IP and Port.
  bindIP: __BK_NODEMGR_FILE_INFO_BIND_IP__
  port: __BK_NODEMGR_FILE_INFO_PORT__

  # advertiseIP advertise ip for external access.
  advertiseIPV4: __BK_NODEMGR_ADVERTISE_IPV4__
  traceServiceName: "file-server-info"
  traceSampleRate: 0

# adminServer defines self admin http server settings.
adminServer:
  # listening IP and Port.
  bindIP: 127.0.0.1
  port: __BK_NODEMGR_FILE_ADMIN_PORT__

  # advertiseIP advertise ip for external access.
  advertiseIPV4: __BK_NODEMGR_ADVERTISE_IPV4__
  traceServiceName: "file-server-admin"
  traceSampleRate: 0

  # defines the authentication mode, currently only rest-server and none is supported.
  authIdentity: __BK_NODEMGR_FILE_ADMIN_AUTH_IDENTITY__

  # defines the JWT server configuration for authentication
  jwtServerConfig:
    # JWT encryption type: symmetric or asymmetric
    cryptoType: symmetric
    # symmetric key for JWT HMAC algorithms (HS256, HS384, HS512)
    symmetricKey: "__BK_NODEMGR_FILE_ADMINSERVER_JWT_SYMMETRIC_KEY__"
    # private key in PEM format for JWT RSA/ECDSA algorithms (RS256, ES256, etc.)
    privateKeyPem: ""
    # token expiration duration (e.g., 1h, 24h)
    tokenExpirationHour: 24

# basicServer defines self basic http server settings.
basicServer:
  # listening IP and Port.
  bindIP: 0.0.0.0
  port: __BK_NODEMGR_FILE_BASIC_PORT__

  # advertiseIP advertise ip for external access.
  advertiseIPV4: __BK_NODEMGR_ADVERTISE_IPV4__
  traceServiceName: "file-server-basic"
  traceSampleRate: 0

  # defines the authentication mode, currently only rest-server and none is supported.
  authIdentity: __BK_NODEMGR_FILE_BASIC_AUTH_IDENTITY__

  # defines the JWT server configuration for authentication
  jwtServerConfig:
    # JWT encryption type: symmetric or asymmetric
    cryptoType: symmetric
    # symmetric key for JWT HMAC algorithms (HS256, HS384, HS512)
    symmetricKey: "__BK_NODEMGR_FILE_BASICSERVER_JWT_SYMMETRIC_KEY__"

# downloadServer defines self node http server settings.
downloadServer:
  # listening IP and Port.
  bindIP: 0.0.0.0
  port: __BK_NODEMGR_FILE_DOWNLOAD_PORT__

  # advertiseIP advertise ip for external access.
  advertiseIPV4: __BK_NODEMGR_ADVERTISE_IPV4__
  traceServiceName: "file-server-download"
  traceSampleRate: 0

# exportServer defines the HTTP server and public address settings for exported package downloads.
exportServer:
  # address must be a full URL with an http or https scheme.
  # When address is empty, it is built from advertiseIPV4:port, using https when the server certFile and keyFile are configured and http otherwise.
  address: "__BK_NODEMGR_FILE_EXPORTSERVER_ADDRESS__"
  bindIP: 0.0.0.0
  port: __BK_NODEMGR_FILE_EXPORT_PORT__
  authIdentity: none

  # defines the JWT server configuration for authentication
  jwtServerConfig:
    # JWT encryption type: symmetric or asymmetric
    cryptoType: symmetric
    # symmetric key for JWT HMAC algorithms (HS256, HS384, HS512)
    symmetricKey: "__BK_NODEMGR_FILE_EXPORTSERVER_JWT_SYMMETRIC_KEY__"

  # advertiseIP advertise ip for external access.
  advertiseIPV4: __BK_NODEMGR_ADVERTISE_IPV4__
  traceServiceName: "file-server-export"
  traceSampleRate: 0

# downloader defines the remote package downloader settings.
# allowHosts allows exact hostnames/literal IPs to download from;
# an empty allowHosts allows all hosts subject to blockHosts denial.
downloader:
  allowHosts: []
  blockHosts: []
  maxBytes: 1073741824
  # Allow reading HTTP_PROXY/HTTPS_PROXY/NO_PROXY environment variables when true; defaults to false.
  useEnvProxy: false
  traceServiceName: "file-server-downloader"
  traceSampleRate: 0

# repo defines the bkrepo related settings.
repo:
  endpoint: "__BK_NODEMGR_REPO_ENDPOINT__"
  # Keep projectID as the raw BKRepo project. In tenantMode=multiple, requests use tenant system and project system.<projectID>, for example blueking becomes system.blueking.
  projectID: "__BK_NODEMGR_REPO_PROJECT_ID__"
  repoName: "__BK_NODEMGR_REPO_REPO_NAME__"
  accessKey: "__BK_NODEMGR_REPO_ACCESS_KEY__"
  secretKey: "__BK_NODEMGR_REPO_SECRET_KEY__"
  traceServiceName: "file-client-repo"
  traceSampleRate: 0


# workspaceFileGroup defines the workspace file group settings.
workspaceFileGroup:
  fullPath: /bk-nodemgr/workspace/

# mountHostDir defines the mount host directory settings.
mountHostDir: "__BK_NODEMGR_FILE_MOUNT_HOST_DIR__"

# defines the GSE (bk-apigw) related settings.
gse:
  # endpoints is a seed list of host:port addresses of esb nodes.
  endpoints:
    - "__BK_NODEMGR_GSE_ENDPOINT__"
  appCode: __BK_NODEMGR_APPCODE__
  appSecret: __BK_NODEMGR_APPSECRET__
  user: admin
  authMode: "un"
  traceServiceName: "file-client-gse"
  traceSampleRate: 0

# user manager settings.
userManager:
  # Enable only on BlueKing platform 7.2; keep all three services in sync.
  # BlueKing 7.3 requires lookup in both single and multiple tenant modes.
  useLegacyUsername: false
  endpoints:
    - "__BK_NODEMGR_USER_MANAGER_ENDPOINT__"
  appCode: __BK_NODEMGR_APPCODE__
  appSecret: __BK_NODEMGR_APPSECRET__
  user: __BK_NODEMGR_VIRTUAL_USER__
  authMode: "un"
  accessToken: ""
  traceServiceName: "file-client-usermanager"
  traceSampleRate: 0

# log settings.
log:
  dir: /bk-nodemgr/log/
  level: __BK_NODEMGR_FILE_LOG_LEVEL__
  maxNum: 10
  maxSizeMB: 200

# etcd settings.
etcd:
  endpoints:
    - __BK_NODEMGR_ADVERTISE_IPV4__:__BK_NODEMGR_ETCD_PORT__
  username: root
  password: __BK_NODEMGR_ETCD_PASSWORD__

# mongodb settings.
mongodb:
  appName: __BK_NODEMGR_MONGODB_APPNAME__-file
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
    traceServiceName: "file"
    traceSampleRate: 0
