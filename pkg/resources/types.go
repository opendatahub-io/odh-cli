package resources

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// Common API group, version, and kind values shared by the resource definitions below.
const (
	versionV1Alpha1 = "v1alpha1"
	versionV1Beta1  = "v1beta1"

	groupApps             = "apps"
	groupKubeflow         = "kubeflow.org"
	groupOperatorsCoreOS  = "operators.coreos.com"
	groupMaistra          = "maistra.io"
	groupServingKServe    = "serving.kserve.io"
	groupStorageMigration = "storagemigration.k8s.io"

	kindStorageVersionMigration = "StorageVersionMigration"

	resourceStorageVersionMigration = "storageversionmigrations"
)

// ResourceType defines a Kubernetes resource with its GroupVersionKind and GroupVersionResource.
type ResourceType struct {
	Group    string
	Version  string
	Kind     string
	Resource string
}

// CRDFQN returns the CRD fully-qualified name for this resource type (e.g., "notebooks.kubeflow.org").
// For core resources with no API group, returns just the resource plural (e.g., "pods").
func (r ResourceType) CRDFQN() string {
	if r.Group == "" {
		return r.Resource
	}

	return r.Resource + "." + r.Group
}

// GVK returns the GroupVersionKind for this resource.
func (r ResourceType) GVK() schema.GroupVersionKind {
	return schema.GroupVersionKind{
		Group:   r.Group,
		Version: r.Version,
		Kind:    r.Kind,
	}
}

// GVR returns the GroupVersionResource for this resource.
func (r ResourceType) GVR() schema.GroupVersionResource {
	return schema.GroupVersionResource{
		Group:    r.Group,
		Version:  r.Version,
		Resource: r.Resource,
	}
}

// ListKind returns the list kind name for this resource (Kind + "List").
func (r ResourceType) ListKind() string {
	return r.Kind + "List"
}

// APIVersion returns the apiVersion string (group/version or just version for core resources).
func (r ResourceType) APIVersion() string {
	if r.Group == "" {
		return r.Version
	}

	return r.Group + "/" + r.Version
}

// TypeMeta returns a metav1.TypeMeta for this resource type.
func (r ResourceType) TypeMeta() metav1.TypeMeta {
	return metav1.TypeMeta{
		APIVersion: r.APIVersion(),
		Kind:       r.Kind,
	}
}

// Unstructured returns a new unstructured.Unstructured with the GVK set.
func (r ResourceType) Unstructured() unstructured.Unstructured {
	obj := unstructured.Unstructured{}
	obj.SetGroupVersionKind(r.GVK())

	return obj
}

// Centralized resource type definitions (Principle VIII)
// All GVK/GVR references MUST use these definitions, not inline construction
//
//nolint:gochecknoglobals // Required by Constitution Principle VIII - centralized GVK/GVR definitions
var (
	// DataScienceCluster is the OpenShift AI DataScienceCluster resource (v2, served by RHOAI 3.x).
	DataScienceCluster = ResourceType{
		Group:    "datasciencecluster.opendatahub.io",
		Version:  "v2",
		Kind:     "DataScienceCluster",
		Resource: "datascienceclusters",
	}

	// DataScienceClusterV1 is the v1 API version, served by RHOAI 2.x clusters.
	DataScienceClusterV1 = ResourceType{
		Group:    "datasciencecluster.opendatahub.io",
		Version:  "v1",
		Kind:     "DataScienceCluster",
		Resource: "datascienceclusters",
	}

	DSCInitialization = ResourceType{
		Group:    "dscinitialization.opendatahub.io",
		Version:  "v2",
		Kind:     "DSCInitialization",
		Resource: "dscinitializations",
	}

	// DSCInitializationV1 is the v1 API version, served by RHOAI 2.x clusters.
	DSCInitializationV1 = ResourceType{
		Group:    "dscinitialization.opendatahub.io",
		Version:  "v1",
		Kind:     "DSCInitialization",
		Resource: "dscinitializations",
	}

	// DataSciencePipelinesApplicationV1 is the DSP DataSciencePipelinesApplication resource (v1).
	DataSciencePipelinesApplicationV1 = ResourceType{
		Group:    "datasciencepipelinesapplications.opendatahub.io",
		Version:  "v1",
		Kind:     "DataSciencePipelinesApplication",
		Resource: "datasciencepipelinesapplications",
	}

	// DataSciencePipelinesApplicationV1Alpha1 is the DSP DataSciencePipelinesApplication resource (v1alpha1).
	DataSciencePipelinesApplicationV1Alpha1 = ResourceType{
		Group:    "datasciencepipelinesapplications.opendatahub.io",
		Version:  versionV1Alpha1,
		Kind:     "DataSciencePipelinesApplication",
		Resource: "datasciencepipelinesapplications",
	}

	// StatefulSet is the Kubernetes StatefulSet resource.
	StatefulSet = ResourceType{
		Group:    groupApps,
		Version:  "v1",
		Kind:     "StatefulSet",
		Resource: "statefulsets",
	}

	// ReplicaSet is the Kubernetes ReplicaSet resource.
	ReplicaSet = ResourceType{
		Group:    groupApps,
		Version:  "v1",
		Kind:     "ReplicaSet",
		Resource: "replicasets",
	}

	// DaemonSet is the Kubernetes DaemonSet resource.
	DaemonSet = ResourceType{
		Group:    groupApps,
		Version:  "v1",
		Kind:     "DaemonSet",
		Resource: "daemonsets",
	}

	// Deployment is the Kubernetes Deployment resource.
	Deployment = ResourceType{
		Group:    groupApps,
		Version:  "v1",
		Kind:     "Deployment",
		Resource: "deployments",
	}

	// Job is the Kubernetes Job resource.
	Job = ResourceType{
		Group:    "batch",
		Version:  "v1",
		Kind:     "Job",
		Resource: "jobs",
	}

	// CronJob is the Kubernetes CronJob resource.
	CronJob = ResourceType{
		Group:    "batch",
		Version:  "v1",
		Kind:     "CronJob",
		Resource: "cronjobs",
	}

	// Namespace is the core Kubernetes Namespace resource.
	Namespace = ResourceType{
		Group:    "",
		Version:  "v1",
		Kind:     "Namespace",
		Resource: "namespaces",
	}

	Pod = ResourceType{
		Group:    "",
		Version:  "v1",
		Kind:     "Pod",
		Resource: "pods",
	}

	Service = ResourceType{
		Group:    "",
		Version:  "v1",
		Kind:     "Service",
		Resource: "services",
	}

	ConfigMap = ResourceType{
		Group:    "",
		Version:  "v1",
		Kind:     "ConfigMap",
		Resource: "configmaps",
	}

	Secret = ResourceType{
		Group:    "",
		Version:  "v1",
		Kind:     "Secret",
		Resource: "secrets",
	}

	ServiceAccount = ResourceType{
		Group:    "",
		Version:  "v1",
		Kind:     "ServiceAccount",
		Resource: "serviceaccounts",
	}

	Role = ResourceType{
		Group:    "rbac.authorization.k8s.io",
		Version:  "v1",
		Kind:     "Role",
		Resource: "roles",
	}

	RoleBinding = ResourceType{
		Group:    "rbac.authorization.k8s.io",
		Version:  "v1",
		Kind:     "RoleBinding",
		Resource: "rolebindings",
	}

	PersistentVolumeClaim = ResourceType{
		Group:    "",
		Version:  "v1",
		Kind:     "PersistentVolumeClaim",
		Resource: "persistentvolumeclaims",
	}

	// Notebook is the Kubeflow Notebook resource.
	Notebook = ResourceType{
		Group:    groupKubeflow,
		Version:  "v1",
		Kind:     "Notebook",
		Resource: "notebooks",
	}

	// CustomResourceDefinition is the Kubernetes CustomResourceDefinition resource.
	CustomResourceDefinition = ResourceType{
		Group:    "apiextensions.k8s.io",
		Version:  "v1",
		Kind:     "CustomResourceDefinition",
		Resource: "customresourcedefinitions",
	}

	// ClusterServiceVersion is the OLM ClusterServiceVersion resource for version detection.
	ClusterServiceVersion = ResourceType{
		Group:    groupOperatorsCoreOS,
		Version:  versionV1Alpha1,
		Kind:     "ClusterServiceVersion",
		Resource: "clusterserviceversions",
	}

	Subscription = ResourceType{
		Group:    groupOperatorsCoreOS,
		Version:  versionV1Alpha1,
		Kind:     "Subscription",
		Resource: "subscriptions",
	}

	// ClusterExtension is the OLM v1 installation request resource.
	ClusterExtension = ResourceType{
		Group:    "olm.operatorframework.io",
		Version:  "v1",
		Kind:     "ClusterExtension",
		Resource: "clusterextensions",
	}

	// ClusterCatalog serves OLM v1 package and channel metadata.
	ClusterCatalog = ResourceType{
		Group:    "olm.operatorframework.io",
		Version:  "v1",
		Kind:     "ClusterCatalog",
		Resource: "clustercatalogs",
	}

	InstallPlan = ResourceType{
		Group:    groupOperatorsCoreOS,
		Version:  versionV1Alpha1,
		Kind:     "InstallPlan",
		Resource: "installplans",
	}

	OperatorGroup = ResourceType{
		Group:    groupOperatorsCoreOS,
		Version:  "v1",
		Kind:     "OperatorGroup",
		Resource: "operatorgroups",
	}

	// ClusterQueue is the Kueue ClusterQueue resource.
	ClusterQueue = ResourceType{
		Group:    "kueue.x-k8s.io",
		Version:  versionV1Beta1,
		Kind:     "ClusterQueue",
		Resource: "clusterqueues",
	}

	// LocalQueue is the Kueue LocalQueue resource.
	LocalQueue = ResourceType{
		Group:    "kueue.x-k8s.io",
		Version:  versionV1Beta1,
		Kind:     "LocalQueue",
		Resource: "localqueues",
	}

	// InferenceService is the KServe InferenceService resource.
	InferenceService = ResourceType{
		Group:    groupServingKServe,
		Version:  versionV1Beta1,
		Kind:     "InferenceService",
		Resource: "inferenceservices",
	}

	// ServingRuntime is the KServe ServingRuntime resource.
	ServingRuntime = ResourceType{
		Group:    groupServingKServe,
		Version:  versionV1Alpha1,
		Kind:     "ServingRuntime",
		Resource: "servingruntimes",
	}

	// RayCluster is the Ray RayCluster resource.
	RayCluster = ResourceType{
		Group:    "ray.io",
		Version:  "v1",
		Kind:     "RayCluster",
		Resource: "rayclusters",
	}

	// RayJob is the Ray RayJob resource.
	RayJob = ResourceType{
		Group:    "ray.io",
		Version:  "v1",
		Kind:     "RayJob",
		Resource: "rayjobs",
	}

	// PyTorchJob is the Kubeflow Training PyTorchJob resource.
	PyTorchJob = ResourceType{
		Group:    groupKubeflow,
		Version:  "v1",
		Kind:     "PyTorchJob",
		Resource: "pytorchjobs",
	}

	// TFJob is the Kubeflow Training TFJob resource.
	TFJob = ResourceType{
		Group:    groupKubeflow,
		Version:  "v1",
		Kind:     "TFJob",
		Resource: "tfjobs",
	}

	// MPIJob is the Kubeflow Training MPIJob resource.
	MPIJob = ResourceType{
		Group:    groupKubeflow,
		Version:  "v1",
		Kind:     "MPIJob",
		Resource: "mpijobs",
	}

	// XGBoostJob is the Kubeflow Training XGBoostJob resource.
	XGBoostJob = ResourceType{
		Group:    groupKubeflow,
		Version:  "v1",
		Kind:     "XGBoostJob",
		Resource: "xgboostjobs",
	}

	// TrainJob is the Kubeflow Trainer v2 TrainJob resource.
	TrainJob = ResourceType{
		Group:    "trainer.kubeflow.org",
		Version:  versionV1Alpha1,
		Kind:     "TrainJob",
		Resource: "trainjobs",
	}

	// GuardrailsOrchestrator is the TrustyAI GuardrailsOrchestrator resource.
	GuardrailsOrchestrator = ResourceType{
		Group:    "trustyai.opendatahub.io",
		Version:  versionV1Alpha1,
		Kind:     "GuardrailsOrchestrator",
		Resource: "guardrailsorchestrators",
	}

	// AppWrapper is the CodeFlare AppWrapper resource.
	AppWrapper = ResourceType{
		Group:    "workload.codeflare.dev",
		Version:  "v1beta2",
		Kind:     "AppWrapper",
		Resource: "appwrappers",
	}

	// OdhDashboardConfig is the OpenShift AI OdhDashboardConfig resource.
	OdhDashboardConfig = ResourceType{
		Group:    "opendatahub.io",
		Version:  "v1alpha",
		Kind:     "OdhDashboardConfig",
		Resource: "odhdashboardconfigs",
	}

	// ClusterAutoscaler is the OpenShift ClusterAutoscaler resource.
	ClusterAutoscaler = ResourceType{
		Group:    "autoscaling.openshift.io",
		Version:  "v1",
		Kind:     "ClusterAutoscaler",
		Resource: "clusterautoscalers",
	}

	// Node is the core Kubernetes Node resource.
	Node = ResourceType{
		Group:    "",
		Version:  "v1",
		Kind:     "Node",
		Resource: "nodes",
	}

	// ClusterVersion is the OpenShift cluster version resource.
	ClusterVersion = ResourceType{
		Group:    "config.openshift.io",
		Version:  "v1",
		Kind:     "ClusterVersion",
		Resource: "clusterversions",
	}

	// AcceleratorProfile is the OpenShift AI AcceleratorProfile resource.
	AcceleratorProfile = ResourceType{
		Group:    "dashboard.opendatahub.io",
		Version:  "v1",
		Kind:     "AcceleratorProfile",
		Resource: "acceleratorprofiles",
	}

	// HardwareProfile is the OpenShift AI HardwareProfile resource in the old API group.
	// During upgrade to 3.x, these are auto-migrated to infrastructure.opendatahub.io.
	HardwareProfile = ResourceType{
		Group:    "dashboard.opendatahub.io",
		Version:  versionV1Alpha1,
		Kind:     "HardwareProfile",
		Resource: "hardwareprofiles",
	}

	// InfrastructureHardwareProfile is the HardwareProfile resource in the infrastructure API group.
	InfrastructureHardwareProfile = ResourceType{
		Group:    "infrastructure.opendatahub.io",
		Version:  "v1",
		Kind:     "HardwareProfile",
		Resource: "hardwareprofiles",
	}

	// LlamaStackDistribution is the LlamaStack distribution configuration resource.
	LlamaStackDistribution = ResourceType{
		Group:    "llamastack.io",
		Version:  versionV1Alpha1,
		Kind:     "LlamaStackDistribution",
		Resource: "llamastackdistributions",
	}

	// OGXServer is the OGX server resource that replaced LlamaStackDistribution in 3.5.
	OGXServer = ResourceType{
		Group:    "ogx.io",
		Version:  versionV1Beta1,
		Kind:     "OGXServer",
		Resource: "ogxservers",
	}

	// Kuadrant is the Kuadrant gateway API resource.
	Kuadrant = ResourceType{
		Group:    "kuadrant.io",
		Version:  versionV1Beta1,
		Kind:     "Kuadrant",
		Resource: "kuadrants",
	}

	// Authorino is the Authorino operator resource.
	Authorino = ResourceType{
		Group:    "operator.authorino.kuadrant.io",
		Version:  versionV1Beta1,
		Kind:     "Authorino",
		Resource: "authorinos",
	}

	// LLMInferenceService is the llm-d LLMInferenceService resource.
	LLMInferenceService = ResourceType{
		Group:    groupServingKServe,
		Version:  versionV1Alpha1,
		Kind:     "LLMInferenceService",
		Resource: "llminferenceservices",
	}

	// ImageStream is the OpenShift ImageStream resource.
	ImageStream = ResourceType{
		Group:    "image.openshift.io",
		Version:  "v1",
		Kind:     "ImageStream",
		Resource: "imagestreams",
	}

	// ImageStreamTag is the OpenShift ImageStreamTag resource.
	// Note: ImageStreamTag names are in the format "imagestream:tag".
	ImageStreamTag = ResourceType{
		Group:    "image.openshift.io",
		Version:  "v1",
		Kind:     "ImageStreamTag",
		Resource: "imagestreamtags",
	}

	// PackageManifest is the OLM PackageManifest resource for operator catalog queries.
	PackageManifest = ResourceType{
		Group:    "packages.operators.coreos.com",
		Version:  "v1",
		Kind:     "PackageManifest",
		Resource: "packagemanifests",
	}

	// HTTPRoute is the Gateway API HTTPRoute resource (used for Ray dashboard routes).
	HTTPRoute = ResourceType{
		Group:    "gateway.networking.k8s.io",
		Version:  "v1",
		Kind:     "HTTPRoute",
		Resource: "httproutes",
	}

	// Gateway is the Gateway API Gateway resource.
	Gateway = ResourceType{
		Group:    "gateway.networking.k8s.io",
		Version:  "v1",
		Kind:     "Gateway",
		Resource: "gateways",
	}

	// OAuthClient is the OpenShift OAuthClient resource (cluster-scoped).
	OAuthClient = ResourceType{
		Group:    "oauth.openshift.io",
		Version:  "v1",
		Kind:     "OAuthClient",
		Resource: "oauthclients",
	}

	// Route is the OpenShift Route resource for external service access.
	Route = ResourceType{
		Group:    "route.openshift.io",
		Version:  "v1",
		Kind:     "Route",
		Resource: "routes",
	}

	// TrustyAIService is the TrustyAI operator's TrustyAIService resource.
	TrustyAIService = ResourceType{
		Group:    "trustyai.opendatahub.io",
		Version:  versionV1Alpha1,
		Kind:     "TrustyAIService",
		Resource: "trustyaiservices",
	}

	// ServiceMeshControlPlane is the OSSM v2 ServiceMeshControlPlane resource.
	ServiceMeshControlPlane = ResourceType{
		Group:    groupMaistra,
		Version:  "v2",
		Kind:     "ServiceMeshControlPlane",
		Resource: "servicemeshcontrolplanes",
	}

	// ServiceMeshMemberRoll is the OSSM ServiceMeshMemberRoll resource.
	ServiceMeshMemberRoll = ResourceType{
		Group:    groupMaistra,
		Version:  "v1",
		Kind:     "ServiceMeshMemberRoll",
		Resource: "servicemeshmemberrolls",
	}

	// ServiceMeshMember is the OSSM v1 ServiceMeshMember resource.
	ServiceMeshMember = ResourceType{
		Group:    groupMaistra,
		Version:  "v1",
		Kind:     "ServiceMeshMember",
		Resource: "servicemeshmembers",
	}

	// VirtualService is the Istio VirtualService resource.
	VirtualService = ResourceType{
		Group:    "networking.istio.io",
		Version:  versionV1Beta1,
		Kind:     "VirtualService",
		Resource: "virtualservices",
	}

	// KnativeServing is the Knative Serving operator resource.
	KnativeServing = ResourceType{
		Group:    "operator.knative.dev",
		Version:  versionV1Beta1,
		Kind:     "KnativeServing",
		Resource: "knativeservings",
	}

	// KnativeEventing is the Knative Eventing operator resource.
	KnativeEventing = ResourceType{
		Group:    "operator.knative.dev",
		Version:  versionV1Beta1,
		Kind:     "KnativeEventing",
		Resource: "knativeeventings",
	}

	// StorageVersionMigration is the stable Kubernetes storage migration API.
	StorageVersionMigration = ResourceType{
		Group: groupStorageMigration, Version: "v1",
		Kind: kindStorageVersionMigration, Resource: resourceStorageVersionMigration,
	}

	// StorageVersionMigrationBeta is the Kubernetes beta storage migration API.
	StorageVersionMigrationBeta = ResourceType{
		Group: groupStorageMigration, Version: versionV1Beta1,
		Kind: kindStorageVersionMigration, Resource: resourceStorageVersionMigration,
	}

	// StorageVersionMigrationAlpha is the Kubernetes alpha storage migration API.
	StorageVersionMigrationAlpha = ResourceType{
		Group: groupStorageMigration, Version: versionV1Alpha1,
		Kind: kindStorageVersionMigration, Resource: resourceStorageVersionMigration,
	}

	// OpenShiftStorageVersionMigration is the OpenShift storage migrator API.
	OpenShiftStorageVersionMigration = ResourceType{
		Group: "migration.k8s.io", Version: versionV1Alpha1,
		Kind: kindStorageVersionMigration, Resource: resourceStorageVersionMigration,
	}

	// KnativeService is the Knative Service (KService) resource.
	KnativeService = ResourceType{
		Group:    "serving.knative.dev",
		Version:  "v1",
		Kind:     "Service",
		Resource: "services",
	}
)
