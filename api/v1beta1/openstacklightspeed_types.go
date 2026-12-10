/*
Copyright 2025.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1beta1

import (
	"github.com/openstack-k8s-operators/lib-common/modules/common/condition"
	"github.com/openstack-k8s-operators/lib-common/modules/common/util"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

const (
	// OpenStackLightspeedContainerImage is the fall-back container image for OpenStackLightspeed
	OpenStackLightspeedContainerImage = "quay.io/openstack-lightspeed/rag-content:os-docs-2026.1-ogx"

	// LCoreContainerImage is the fall-back container image for LCore
	LCoreContainerImage = "quay.io/lightspeed-core/lightspeed-stack:dev-latest@sha256:6f6c02d94242cdb167f9fb26114c20fcf180e9beb849aed9bb898eb380c90b1d"

	// OGXContainerImage is the fall-back container image for OGX.
	OGXContainerImage = LCoreContainerImage

	// ExporterContainerImage is the fall-back container image for the Dataverse Exporter
	ExporterContainerImage = "quay.io/lightspeed-core/lightspeed-to-dataverse-exporter:latest"

	// PostgresContainerImage is the fall-back container image for PostgreSQL
	PostgresContainerImage = "quay.io/sclorg/postgresql-16-c10s:latest"

	// OKPContainerImage is the fall-back container image for OKP (Offline Knowledge Portal)
	OKPContainerImage = "registry.redhat.io/offline-knowledge-portal/rhokp-rhel9:latest"

	// MaxTokensForResponseDefault is the default maximum number of tokens that should be used for response
	MaxTokensForResponseDefault = 2048
)

// DevSpec is the internal structure for the Dev field. Not exposed in the CRD.
// This means that there are no sub-schemas and no defaults, so all fields need to get defaults from functions.
// May change at any time without backward compatibility.
//
// Supported fields:
//   - okpChunkFilterQuery: Solr filter query for OKP searches (default: version-aware query combining detected OpenStack and OCP versions)
//   - okpRagOnly: when true, only OKP is used as a RAG source (default: true)
//   - resourcePollInterval: requeue interval in seconds while waiting for resources to become ready (default: 60)
type DevSpec struct {
	OKPChunkFilterQuery  string `json:"okpChunkFilterQuery,omitempty"`
	OKPRagOnly           *bool  `json:"okpRagOnly,omitempty"`
	ResourcePollInterval int    `json:"resourcePollInterval,omitempty"`
}

// OKPSpec defines configuration for the Offline Knowledge Portal (OKP).
type OKPSpec struct {
	// +kubebuilder:validation:Optional
	// +kubebuilder:default=true
	// Offline controls how source URLs are resolved.
	// When true, uses parent_id (offline/Mimir-style).
	// When false, uses reference_url (online).
	Offline *bool `json:"offline,omitempty"`

	// +kubebuilder:validation:Optional
	// AccessKey is the name of the Secret containing the access key for the OKP server.
	// The secret must contain a key named "access_key".
	// An access key can be obtained from https://access.redhat.com/offline/access
	AccessKey string `json:"accessKey,omitempty"`

	// +kubebuilder:validation:Optional
	// +kubebuilder:default:={requests: {cpu: "500m", memory: "2Gi"}, limits: {cpu: "2", memory: "4Gi"}}
	// Resources sets compute resources for the Offline Knowledge Portal container.
	Resources corev1.ResourceRequirements `json:"resources,omitempty"`

	// +kubebuilder:validation:Optional
	// ContainerImage overrides the OKP container image. When unset, the operator default is used.
	ContainerImage string `json:"containerImage,omitempty"`
}

// OGXSpec defines configuration for the OGX container.
type OGXSpec struct {
	// +kubebuilder:validation:Optional
	// +kubebuilder:default:={requests: {cpu: "500m", memory: "2Gi"}, limits: {cpu: "2", memory: "8Gi"}}
	// Resources sets compute resources for the OGX container
	// in the lightspeed-stack deployment.
	Resources corev1.ResourceRequirements `json:"resources,omitempty"`

	// +kubebuilder:validation:Optional
	// +kubebuilder:default="all=info"
	// +kubebuilder:validation:Pattern=`^\w+(?:=\w+)?(?:,\w+(?:=\w+)?)*$`
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="OGX Log Level"
	// Log level configuration for the OGX container. Supports standard levels (INFO, DEBUG) or fine-grained control using format "component=level,component=level" (e.g., "core=debug,providers=info").
	LogLevel string `json:"logLevel,omitempty"`

	// +kubebuilder:validation:Optional
	// ContainerImage overrides the OGX container image. When unset, the operator default is used.
	ContainerImage string `json:"containerImage,omitempty"`
}

// DatabaseSpec defines configuration for persistent PostgreSQL storage.
type DatabaseSpec struct {
	// +kubebuilder:validation:Optional
	// Size of the PersistentVolumeClaim for PostgreSQL data. Defaults to 1Gi.
	Size resource.Quantity `json:"size,omitempty"`

	// +kubebuilder:validation:Optional
	// StorageClass name for the PersistentVolumeClaim. If omitted, the cluster's
	// default StorageClass is used.
	Class string `json:"class,omitempty"`

	// +kubebuilder:validation:Optional
	// +kubebuilder:default:={requests: {cpu: "30m", memory: "300Mi"}, limits: {cpu: "500m", memory: "2Gi"}}
	// Rarources sets compute resources for the PostgreSQL container.
	Resources corev1.ResourceRequirements `json:"resources,omitempty"`

	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Enum=DEBUG;INFO
	// +kubebuilder:default="INFO"
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="PostgreSQL Log Level"
	// Log level for the PostgreSQL container. When set to DEBUG, enables logging of all SQL statements (log_statement = all).
	LogLevel string `json:"logLevel,omitempty"`

	// +kubebuilder:validation:Optional
	// ContainerImage overrides the PostgreSQL container image. When unset, the operator default is used.
	ContainerImage string `json:"containerImage,omitempty"`
}

// LCoreSpec defines configuration for the lightspeed-service-api container.
type LCoreSpec struct {
	// +kubebuilder:validation:Optional
	// CustomServiceConfig is a YAML mapping recursively merged into the generated
	// Lightspeed Stack configuration. Custom values override generated values;
	// lists and scalar values are replaced rather than merged.
	CustomServiceConfig string `json:"customServiceConfig,omitempty"`

	// +kubebuilder:validation:Optional
	// +kubebuilder:default:={requests: {cpu: "250m", memory: "512Mi"}, limits: {cpu: "1", memory: "2Gi"}}
	// Resources sets compute resources for the lightspeed-service-api
	// container in the lightspeed-stack deployment.
	Resources corev1.ResourceRequirements `json:"resources,omitempty"`

	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Enum=DEBUG;INFO;WARNING;ERROR;CRITICAL
	// +kubebuilder:default="INFO"
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="Lightspeed Stack Log Level"
	// Log level for the lightspeed-service-api container. Supports standard Python log levels: DEBUG, INFO, WARNING, ERROR, CRITICAL.
	LogLevel string `json:"logLevel,omitempty"`

	// +kubebuilder:validation:Optional
	// ContainerImage overrides the lightspeed-service-api container image. When unset, the operator default is used.
	ContainerImage string `json:"containerImage,omitempty"`
}

// RAG defines configuration for the RAG vector database init container.
type RAG struct {
	// +kubebuilder:validation:Optional
	// ContainerImage overrides the RAG init-container image. When unset, the operator default is used.
	ContainerImage string `json:"containerImage,omitempty"`
}

// QuotaLimiterSpec defines a single quota limiter enforced by lightspeed-stack.
type QuotaLimiterSpec struct {
	// +kubebuilder:validation:Required
	// Name is a human-readable identifier for the limiter.
	Name string `json:"name"`

	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Enum=userLimiter;clusterLimiter
	// Type of the limiter: userLimiter enforces quota per user, clusterLimiter enforces quota across the whole cluster.
	Type string `json:"type"`

	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Minimum=0
	// InitialQuota is the number of tokens granted when the limiter resets.
	InitialQuota int `json:"initialQuota"`

	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Minimum=0
	// QuotaIncrease is the number of tokens added by the scheduler for this limiter.
	QuotaIncrease int `json:"quotaIncrease"`

	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Pattern=`^[1-9]\d*\s+(second|seconds|minute|minutes|hour|hours|day|days|week|weeks|month|months)(\s+[1-9]\d*\s+(second|seconds|minute|minutes|hour|hours|day|days|week|weeks|month|months))*$`
	// Period is the quota reset interval, expressed as an interval literal (e.g. "1 hour", "30 seconds", "1 day", "1 hour 30 minutes").
	Period string `json:"period"`
}

// QuotaSchedulerSpec defines the background quota scheduler configuration.
type QuotaSchedulerSpec struct {
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:default=5
	// Period is the interval, in seconds, at which the scheduler checks limiters for reset/increase.
	Period int `json:"period,omitempty"`

	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:default=10
	// DatabaseReconnectionCount is the number of times the scheduler retries connecting to the database.
	DatabaseReconnectionCount int `json:"databaseReconnectionCount,omitempty"`

	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:default=1
	// DatabaseReconnectionDelay is the delay, in seconds, between database reconnection attempts.
	DatabaseReconnectionDelay int `json:"databaseReconnectionDelay,omitempty"`
}

// QuotaSpec defines quota enforcement configuration for lightspeed-stack.
// Quota enforcement is opt-in: when Limiters is empty, no quota_handlers config is rendered.
type QuotaSpec struct {
	// +kubebuilder:validation:Optional
	// Limiters configures the quota limiters enforced by lightspeed-stack.
	// When empty, quota enforcement is disabled.
	Limiters []QuotaLimiterSpec `json:"limiters,omitempty"`

	// +kubebuilder:validation:Optional
	// Scheduler configures the background quota reset/increase scheduler.
	Scheduler *QuotaSchedulerSpec `json:"scheduler,omitempty"`

	// +kubebuilder:validation:Optional
	// +kubebuilder:default=false
	// EnableTokenHistory enables the token_usage table for per-user/model/provider accounting.
	EnableTokenHistory bool `json:"enableTokenHistory,omitempty"`
}

// OpenStackLightspeedSpec defines the desired state of OpenStackLightspeed
type OpenStackLightspeedSpec struct {
	OpenStackLightspeedCore `json:",inline"`

	// +kubebuilder:validation:Optional
	// +kubebuilder:default:={}
	// Database configures persistent storage for PostgreSQL data.
	// A PersistentVolumeClaim is always created and mounted; when Database
	// is omitted, the default size is used and the cluster's default
	// StorageClass applies.
	Database *DatabaseSpec `json:"database,omitempty"`

	// +kubebuilder:validation:Optional
	// +kubebuilder:default:={}
	// OKP configures the Offline Knowledge Portal (OKP) RAG source.
	OKP *OKPSpec `json:"okp,omitempty"`

	// +kubebuilder:validation:Optional
	// Quotas configures quota enforcement (limiters, scheduler, token history) for lightspeed-stack.
	// When omitted or Limiters is empty, quota enforcement is disabled.
	Quotas *QuotaSpec `json:"quotas,omitempty"`

	// +kubebuilder:validation:Optional
	// +kubebuilder:pruning:PreserveUnknownFields
	// Dev contains developer/experimental configuration.
	// This section is not part of the stable API and may change at any time without backward compatibility.
	Dev runtime.RawExtension `json:"dev,omitempty"`
}

// DataverseExporterFeedback defines feedback collection configuration for the dataverse exporter.
type DataverseExporterFeedback struct {
	// +kubebuilder:validation:Optional
	// +kubebuilder:default=true
	// Enable feedback collection.
	Enabled *bool `json:"enabled,omitempty"`
}

// DataverseExporterTranscripts defines conversation transcript collection configuration for the dataverse exporter.
type DataverseExporterTranscripts struct {
	// +kubebuilder:validation:Optional
	// Enable conversation transcripts collection.
	Enabled bool `json:"enabled,omitempty"`
}

// DataverseExporter defines configuration for the dataverse exporter sidecar.
type DataverseExporter struct {
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Enum=DEBUG;INFO;WARNING;ERROR;CRITICAL
	// +kubebuilder:default="INFO"
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="Dataverse Exporter Log Level"
	// Log level for the dataverse exporter sidecar container. Supports standard Python log levels: DEBUG, INFO, WARNING, ERROR, CRITICAL.
	LogLevel string `json:"logLevel,omitempty"`

	// +kubebuilder:validation:Optional
	// Feedback configures user feedback collection.
	Feedback *DataverseExporterFeedback `json:"feedback,omitempty"`

	// +kubebuilder:validation:Optional
	// Transcripts configures conversation transcript collection.
	Transcripts *DataverseExporterTranscripts `json:"transcripts,omitempty"`

	// +kubebuilder:validation:Optional
	// ContainerImage overrides the dataverse exporter sidecar container image. When unset, the operator default is used.
	ContainerImage string `json:"containerImage,omitempty"`
}

// OpenStackLightspeedModelSpec defines one selectable LLM model.
type OpenStackLightspeedModelSpec struct {
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Pattern=`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="Model Alias"
	// Name is the Kubernetes-style alias for this configured model.
	Name string `json:"name"`

	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Pattern=`^https?://.+`
	// URL pointing to the LLM endpoint.
	LLMEndpoint string `json:"llmEndpoint"`

	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Enum=azure_openai;openai;watsonx;rhoai_vllm;rhelai_vllm;gemini
	// Type of the provider serving the LLM.
	LLMEndpointType string `json:"llmEndpointType"`

	// +kubebuilder:validation:Required
	// Secret name containing API token for the LLM endpoint.
	// The secret must contain a field named "apitoken" which holds the token value.
	LLMCredentials string `json:"llmCredentials"`

	// +kubebuilder:validation:Required
	// Model name to use at the API endpoint provided in llmEndpoint.
	ModelName string `json:"modelName"`

	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:MinLength=1
	// ModelID is the model identifier exposed by lightspeed-stack and OGX to
	// clients. Defaults to name. Set it to the real model name (for example
	// "gpt-5.6-terra") when the alias cannot be used, since the alias must be
	// a Kubernetes-style name that cannot contain dots.
	ModelID string `json:"modelID,omitempty"`

	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Minimum=1
	// MaxTokensForResponse defines the maximum number of tokens to be used for response generation.
	MaxTokensForResponse int `json:"maxTokensForResponse,omitempty"`

	// +kubebuilder:validation:Optional
	// Project ID for LLM providers that require it (e.g., WatsonX).
	LLMProjectID string `json:"llmProjectID,omitempty"`

	// +kubebuilder:validation:Optional
	// Deployment name for LLM providers that require it (e.g., Microsoft Azure OpenAI).
	LLMDeploymentName string `json:"llmDeploymentName,omitempty"`

	// +kubebuilder:validation:Optional
	// LLM API version for LLM providers that require it (e.g., Microsoft Azure OpenAI).
	LLMAPIVersion string `json:"llmAPIVersion,omitempty"`
}

// OpenStackLightspeedCore defines the desired state of OpenStackLightspeed
type OpenStackLightspeedCore struct {
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinLength=1
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="Default Model"
	// DefaultModel is the model alias selected by default for inference.
	DefaultModel string `json:"defaultModel"`

	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinItems=1
	// +listType=map
	// +listMapKey=name
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="Models"
	// Models configures available LLM models.
	Models []OpenStackLightspeedModelSpec `json:"models"`

	// +kubebuilder:validation:Optional
	// +operator-sdk:csv:customresourcedefinitions:type=spec,displayName="TLS CA Certificate Bundle"
	// Name of a ConfigMap containing additional CA certificates to merge into
	// the shared trust bundle used by application components, including model connections.
	TLSCACertBundle string `json:"tlsCACertBundle,omitempty"`

	// +kubebuilder:validation:Optional
	// +kubebuilder:default:={}
	// DataverseExporter configures the dataverse exporter sidecar (feedback, transcripts, logging).
	DataverseExporter *DataverseExporter `json:"dataverseExporter,omitempty"`

	// +kubebuilder:validation:Optional
	// +kubebuilder:default:={}
	// OGX configures the OGX container.
	OGX *OGXSpec `json:"ogx,omitempty"`

	// +kubebuilder:validation:Optional
	// +kubebuilder:default:={}

	// LCore configures the lightspeed-service-api container.
	LCore *LCoreSpec `json:"lcore,omitempty"`

	// +kubebuilder:validation:Optional
	// RAG configures the RAG vector database init container.
	RAG *RAG `json:"rag,omitempty"`
}

// OpenStackLightspeedStatus defines the observed state of OpenStackLightspeed
type OpenStackLightspeedStatus struct {
	// Conditions
	Conditions condition.Conditions `json:"conditions,omitempty" optional:"true"`

	// ObservedGeneration - the most recent generation observed for this object.
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Status",type="string",JSONPath=".status.conditions[0].status",description="Status"
// +kubebuilder:printcolumn:name="Message",type="string",JSONPath=".status.conditions[0].message",description="Message"
// +operator-sdk:csv:customresourcedefinitions:resources={{Deployment,v1,lightspeed-stack-deployment}}
// +operator-sdk:csv:customresourcedefinitions:resources={{Deployment,v1,lightspeed-postgres-server}}
// +operator-sdk:csv:customresourcedefinitions:resources={{Service,v1,lightspeed-app-server}}
// +operator-sdk:csv:customresourcedefinitions:resources={{Service,v1,lightspeed-postgres-server}}
// +operator-sdk:csv:customresourcedefinitions:resources={{ConfigMap,v1,ogx-config}}
// +operator-sdk:csv:customresourcedefinitions:resources={{ConfigMap,v1,lightspeed-stack-config}}
// +operator-sdk:csv:customresourcedefinitions:resources={{ConfigMap,v1,lightspeed-postgres-conf}}
// +operator-sdk:csv:customresourcedefinitions:resources={{Secret,v1,lightspeed-postgres-secret}}
// +operator-sdk:csv:customresourcedefinitions:resources={{Secret,v1,lightspeed-postgres-bootstrap}}
// +operator-sdk:csv:customresourcedefinitions:resources={{Secret,v1,metrics-reader-token}}
// +operator-sdk:csv:customresourcedefinitions:resources={{Secret,v1,lightspeed-tls}}
// +operator-sdk:csv:customresourcedefinitions:resources={{Secret,v1,lightspeed-postgres-certs}}
// +operator-sdk:csv:customresourcedefinitions:resources={{ServiceAccount,v1,lightspeed-app-server}}
// +operator-sdk:csv:customresourcedefinitions:resources={{NetworkPolicy,v1,lightspeed-app-server}}
// +operator-sdk:csv:customresourcedefinitions:resources={{NetworkPolicy,v1,lightspeed-postgres-server}}
// +operator-sdk:csv:customresourcedefinitions:resources={{PersistentVolumeClaim,v1,openstack-lightspeed-database}}
// +operator-sdk:csv:customresourcedefinitions:resources={{ClusterRole,v1,lightspeed-app-server-sar-role}}
// +operator-sdk:csv:customresourcedefinitions:resources={{ClusterRoleBinding,v1,lightspeed-app-server-sar-role-binding}}
// +operator-sdk:csv:customresourcedefinitions:resources={{Subscription,v1alpha1}}
// +operator-sdk:csv:customresourcedefinitions:resources={{ClusterServiceVersion,v1alpha1}}
// +operator-sdk:csv:customresourcedefinitions:resources={{InstallPlan,v1alpha1}}

// OpenStackLightspeed is the Schema for the openstacklightspeeds API
type OpenStackLightspeed struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   OpenStackLightspeedSpec   `json:"spec,omitempty"`
	Status OpenStackLightspeedStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// OpenStackLightspeedList contains a list of OpenStackLightspeed
type OpenStackLightspeedList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []OpenStackLightspeed `json:"items"`
}

func init() {
	SchemeBuilder.Register(&OpenStackLightspeed{}, &OpenStackLightspeedList{})
}

// IsReady - returns true if OpenStackLightspeed is reconciled successfully
func (instance OpenStackLightspeed) IsReady() bool {
	return instance.Status.Conditions.IsTrue(OpenStackLightspeedReadyCondition)
}

// OpenStackLightspeedDefaults holds the default values that should be used across
// the operator's code (e.g., default images)
type OpenStackLightspeedDefaults struct {
	RAGImageURL          string
	LCoreImageURL        string
	OGXImageURL          string
	ExporterImageURL     string
	PostgresImageURL     string
	OKPImageURL          string
	MaxTokensForResponse int
}

// OpenStackLightspeedDefaultValues is an instance of OpenStackLightspeedDefaults that holds
// the default values that should be used across the operator's code (e.g., default images).
// Initialized in SetupDefaults() at the start of the operator.
var OpenStackLightspeedDefaultValues OpenStackLightspeedDefaults

// SetupDefaults - initializes OpenStackLightspeedDefaultValues with default values from env vars
func SetupDefaults() {
	// Acquire environmental defaults and initialize OpenStackLightspeed defaults with them
	openStackLightspeedDefaults := OpenStackLightspeedDefaults{
		RAGImageURL: util.GetEnvVar(
			"RELATED_IMAGE_OPENSTACK_LIGHTSPEED_IMAGE_URL_DEFAULT", OpenStackLightspeedContainerImage),
		LCoreImageURL: util.GetEnvVar(
			"RELATED_IMAGE_LCORE_IMAGE_URL_DEFAULT", LCoreContainerImage),
		OGXImageURL: util.GetEnvVar(
			"RELATED_IMAGE_OGX_IMAGE_URL_DEFAULT", OGXContainerImage),
		ExporterImageURL: util.GetEnvVar(
			"RELATED_IMAGE_EXPORTER_IMAGE_URL_DEFAULT", ExporterContainerImage),
		PostgresImageURL: util.GetEnvVar(
			"RELATED_IMAGE_POSTGRES_IMAGE_URL_DEFAULT", PostgresContainerImage),
		OKPImageURL: util.GetEnvVar(
			"RELATED_IMAGE_OKP_IMAGE_URL_DEFAULT", OKPContainerImage),
		MaxTokensForResponse: MaxTokensForResponseDefault,
	}

	OpenStackLightspeedDefaultValues = openStackLightspeedDefaults
}
