module github.com/ubgo/filesystem/examples

go 1.26.0

require (
	cloud.google.com/go/storage v1.69.0
	entgo.io/ent v0.14.6
	github.com/Azure/azure-sdk-for-go/sdk/storage/azblob v1.8.2
	github.com/aws/aws-sdk-go-v2 v1.47.1
	github.com/aws/aws-sdk-go-v2/credentials v1.20.7
	github.com/aws/aws-sdk-go-v2/service/s3 v1.114.0
	github.com/aws/aws-sdk-go-v2/service/sqs v1.52.2
	github.com/fsouza/fake-gcs-server v1.56.1
	github.com/gorilla/mux v1.8.1
	github.com/johannesboyne/gofakes3 v1.2.0
	github.com/ncruces/go-sqlite3/gormlite v0.34.0
	github.com/pkg/sftp v1.13.11
	github.com/ubgo/filesystem v0.1.4
	github.com/ubgo/filesystem/adapters/azure v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/adapters/gcs v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/adapters/s3 v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/adapters/sftp v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/contrib/imaging v0.1.7
	github.com/ubgo/filesystem/contrib/otel v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/contrib/tus v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/jobs v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/jobs/diskjobs v0.1.0
	github.com/ubgo/filesystem/records v0.1.12
	github.com/ubgo/sqlb v0.1.11
	github.com/ubgo/sqlb/contrib/migrate v0.1.25
	go.opentelemetry.io/otel v1.47.0
	go.opentelemetry.io/otel/sdk v1.47.0
	go.opentelemetry.io/otel/sdk/metric v1.47.0
	golang.org/x/crypto v0.57.0
	gorm.io/gorm v1.31.2
	modernc.org/sqlite v1.60.1
)

require (
	ariga.io/atlas v0.36.2-0.20250730182955-2c6300d0a3e1 // indirect
	github.com/agext/levenshtein v1.2.3 // indirect
	github.com/apparentlymart/go-textseg/v15 v15.0.0 // indirect
	github.com/aws/aws-sdk-go-v2/config v1.33.6 // indirect
	github.com/aws/aws-sdk-go-v2/feature/cloudfront/sign v1.12.4 // indirect
	github.com/bmatcuk/doublestar v1.3.4 // indirect
	github.com/go-openapi/inflect v0.19.0 // indirect
	github.com/google/go-cmp v0.7.0 // indirect
	github.com/hashicorp/hcl/v2 v2.18.1 // indirect
	github.com/jinzhu/inflection v1.0.0 // indirect
	github.com/jinzhu/now v1.1.5 // indirect
	github.com/mitchellh/go-wordwrap v1.0.1 // indirect
	github.com/ncruces/go-sqlite3 v0.34.0 // indirect
	github.com/ncruces/go-sqlite3-wasm/v2 v2.1.35300 // indirect
	github.com/ncruces/julianday v1.0.0 // indirect
	github.com/tus/lockfile v1.2.0 // indirect
	github.com/zclconf/go-cty v1.14.4 // indirect
	github.com/zclconf/go-cty-yaml v1.1.0 // indirect
	golang.org/x/mod v0.41.0 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

require (
	cel.dev/expr v0.25.2 // indirect
	cloud.google.com/go v0.123.0 // indirect
	cloud.google.com/go/auth v0.24.0 // indirect
	cloud.google.com/go/auth/oauth2adapt v0.3.0 // indirect
	cloud.google.com/go/compute/metadata v0.10.0 // indirect
	cloud.google.com/go/iam v1.12.0 // indirect
	cloud.google.com/go/monitoring v1.30.0 // indirect
	cloud.google.com/go/pubsub/v2 v2.6.2 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/azcore v1.23.2
	github.com/Azure/azure-sdk-for-go/sdk/internal v1.12.0 // indirect
	github.com/Azure/azure-sdk-for-go/sdk/storage/internal v0.1.0 // indirect
	github.com/GoogleCloudPlatform/opentelemetry-operations-go/detectors/gcp v1.35.0 // indirect
	github.com/GoogleCloudPlatform/opentelemetry-operations-go/exporter/metric v0.57.0 // indirect
	github.com/GoogleCloudPlatform/opentelemetry-operations-go/internal/resourcemapping v0.57.0 // indirect
	github.com/apache/arrow-go/v18 v18.7.0 // indirect
	github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream v1.7.20 // indirect
	github.com/aws/aws-sdk-go-v2/feature/ec2/imds v1.20.1 // indirect
	github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager v0.4.13 // indirect
	github.com/aws/aws-sdk-go-v2/internal/configsources v1.5.4 // indirect
	github.com/aws/aws-sdk-go-v2/internal/endpoints/v2 v2.8.4 // indirect
	github.com/aws/aws-sdk-go-v2/internal/v4a v1.5.4 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding v1.13.19 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/checksum v1.11.5 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/presigned-url v1.14.4 // indirect
	github.com/aws/aws-sdk-go-v2/service/internal/s3shared v1.20.4 // indirect
	github.com/aws/aws-sdk-go-v2/service/signin v1.10.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/sso v1.38.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/ssooidc v1.43.2 // indirect
	github.com/aws/aws-sdk-go-v2/service/sts v1.51.2
	github.com/aws/smithy-go v1.28.2 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/cncf/xds/go v0.0.0-20260202195803-dba9d589def2 // indirect
	github.com/dustin/go-humanize v1.0.1 // indirect
	github.com/envoyproxy/go-control-plane/envoy v1.37.0 // indirect
	github.com/envoyproxy/protoc-gen-validate v1.3.3 // indirect
	github.com/fclairamb/ftpserverlib v0.32.4
	github.com/felixge/httpsnoop v1.1.0 // indirect
	github.com/go-jose/go-jose/v4 v4.1.4 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/goccy/go-json v0.10.6 // indirect
	github.com/google/flatbuffers v25.12.19+incompatible // indirect
	github.com/google/renameio/v2 v2.0.0 // indirect
	github.com/google/s2a-go v0.1.10 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/googleapis/enterprise-certificate-proxy v0.3.22 // indirect
	github.com/googleapis/gax-go/v2 v2.26.2 // indirect
	github.com/gorilla/handlers v1.5.2 // indirect
	github.com/jlaffaye/ftp v0.2.4 // indirect
	github.com/klauspost/compress v1.19.2 // indirect
	github.com/klauspost/cpuid/v2 v2.4.0 // indirect
	github.com/kr/fs v0.1.0 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.0.0 // indirect
	github.com/pierrec/lz4/v4 v4.1.34 // indirect
	github.com/pkg/xattr v0.4.12 // indirect
	github.com/planetscale/vtprotobuf v0.6.1-0.20240319094008-0393e58bdf10 // indirect
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	github.com/ryszard/goskiplist v0.0.0-20150312221310-2dfbae5fcf46 // indirect
	github.com/spf13/afero v1.15.0
	github.com/spiffe/go-spiffe/v2 v2.8.1 // indirect
	github.com/tus/tusd/v2 v2.10.1
	github.com/ubgo/filesystem/adapters/cloudinary v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/adapters/dropbox v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/adapters/ftp v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/adapters/gdrive v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/adapters/onedrive v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/adapters/sqlblob v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/adapters/vercelblob v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/adapters/webdav v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/contrib/archive v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/contrib/cloudflare v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/contrib/cloudfront v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/contrib/crypt v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/contrib/ent v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/contrib/gorm v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/contrib/imaging/dimensions v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/contrib/imaging/focal v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/contrib/imaging/variants v0.1.0
	github.com/ubgo/filesystem/contrib/keynorm v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/contrib/notify v0.1.0
	github.com/ubgo/filesystem/contrib/notify/eventgrid v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/contrib/notify/pubsub v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/contrib/notify/sqs v0.0.0-00010101000000-000000000000
	github.com/ubgo/filesystem/contrib/sqlc v0.0.0-00010101000000-000000000000
	github.com/zeebo/xxh3 v1.1.0 // indirect
	go.opencensus.io v0.24.0 // indirect
	go.opentelemetry.io/auto/sdk v1.2.1 // indirect
	go.opentelemetry.io/contrib/detectors/gcp v1.45.0 // indirect
	go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc v0.69.0 // indirect
	go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp v0.69.0 // indirect
	go.opentelemetry.io/otel/log v1.47.0 // indirect
	go.opentelemetry.io/otel/metric v1.47.0 // indirect
	go.opentelemetry.io/otel/trace v1.47.0 // indirect
	go.shabbyrobe.org/gocovmerge v0.0.0-20230507111327-fa4f82cfbf4d // indirect
	golang.org/x/exp v0.0.0-20260813180055-c1d0aacb2297 // indirect
	golang.org/x/image v0.46.0 // indirect
	golang.org/x/net v0.59.0
	golang.org/x/oauth2 v0.37.0
	golang.org/x/sync v0.23.0 // indirect
	golang.org/x/sys v0.48.0 // indirect
	golang.org/x/text v0.42.0 // indirect
	golang.org/x/time v0.16.0 // indirect
	golang.org/x/tools v0.51.0 // indirect
	google.golang.org/api v0.300.0
	google.golang.org/genproto v0.0.0-20260715232425-e75dac1f907d // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20260715232425-e75dac1f907d // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260921155816-b14227669459 // indirect
	google.golang.org/grpc v1.84.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
	modernc.org/libc v1.77.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
)

replace (
	github.com/ubgo/filesystem => ../
	github.com/ubgo/filesystem/adapters/azure => ../adapters/azure
	github.com/ubgo/filesystem/adapters/gcs => ../adapters/gcs
	github.com/ubgo/filesystem/adapters/s3 => ../adapters/s3
	github.com/ubgo/filesystem/adapters/sftp => ../adapters/sftp
	github.com/ubgo/filesystem/contrib/imaging => ../contrib/imaging
	github.com/ubgo/filesystem/contrib/otel => ../contrib/otel
	github.com/ubgo/filesystem/contrib/tus => ../contrib/tus
	github.com/ubgo/filesystem/jobs => ../jobs
	github.com/ubgo/filesystem/jobs/diskjobs => ../jobs/diskjobs
	github.com/ubgo/filesystem/records => ../records
)

replace github.com/ubgo/filesystem/contrib/archive => ../contrib/archive

replace github.com/ubgo/filesystem/contrib/crypt => ../contrib/crypt

replace github.com/ubgo/filesystem/adapters/ftp => ../adapters/ftp

replace github.com/ubgo/filesystem/adapters/webdav => ../adapters/webdav

replace github.com/ubgo/filesystem/adapters/sqlblob => ../adapters/sqlblob

replace github.com/ubgo/filesystem/contrib/cloudfront => ../contrib/cloudfront

replace github.com/ubgo/filesystem/contrib/cloudflare => ../contrib/cloudflare

replace github.com/ubgo/filesystem/contrib/keynorm => ../contrib/keynorm

replace github.com/ubgo/filesystem/adapters/gdrive => ../adapters/gdrive

replace github.com/ubgo/filesystem/adapters/dropbox => ../adapters/dropbox

replace github.com/ubgo/filesystem/adapters/onedrive => ../adapters/onedrive

replace github.com/ubgo/filesystem/adapters/vercelblob => ../adapters/vercelblob

replace github.com/ubgo/filesystem/adapters/cloudinary => ../adapters/cloudinary

replace github.com/ubgo/filesystem/contrib/ent => ../contrib/ent

replace github.com/ubgo/filesystem/contrib/gorm => ../contrib/gorm

replace github.com/ubgo/filesystem/contrib/sqlc => ../contrib/sqlc

replace github.com/ubgo/filesystem/contrib/notify => ../contrib/notify

replace github.com/ubgo/filesystem/contrib/notify/sqs => ../contrib/notify/sqs

replace github.com/ubgo/filesystem/contrib/notify/pubsub => ../contrib/notify/pubsub

replace github.com/ubgo/filesystem/contrib/notify/eventgrid => ../contrib/notify/eventgrid

replace github.com/ubgo/filesystem/contrib/imaging/variants => ../contrib/imaging/variants

replace github.com/ubgo/filesystem/contrib/imaging/dimensions => ../contrib/imaging/dimensions

replace github.com/ubgo/filesystem/contrib/imaging/focal => ../contrib/imaging/focal
