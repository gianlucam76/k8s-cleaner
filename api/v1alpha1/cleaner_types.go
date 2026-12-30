/*
Copyright 2023. projectsveltos.io. All rights reserved.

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

package v1alpha1

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	runtime "k8s.io/apimachinery/pkg/runtime"

	libsveltosv1beta1 "github.com/projectsveltos/libsveltos/api/v1beta1"
)

// Action specifies the action to take on matching resources
// +kubebuilder:validation:Enum:=Delete;Transform;Scan
type Action string

const (
	// ActionDelete will delete the resource
	ActionDelete = Action("Delete")

	// ActionTransform will update object
	ActionTransform = Action("Transform")

	// ActionScan will identify matching objects. No action is taken on those.
	ActionScan = Action("Scan")
)

const (
	// CleanerFinalizer allows Reconciler to clean up resources associated with
	// Cleaner instance before removing it from the apiserver.
	CleanerFinalizer = "projectsveltos.io/cleaner-finalizer"

	// SkipAnnotation, when set to "true" on a resource, tells every Cleaner to
	// leave that resource alone: the resource is not evaluated, so it is never
	// deleted, transformed, reported or counted as a match, whatever the Action.
	SkipAnnotation = "k8s-cleaner.projectsveltos.io/skip"
)

// DeleteOptions contains options for delete requests. It's generally a subset
// of metav1.DeleteOptions.
type DeleteOptions struct {
	// GracePeriodSeconds is the duration in seconds before the object should be
	// deleted. Value must be non-negative integer. The value zero indicates
	// delete immediately. If this value is nil, the default grace period for the
	// specified type will be used.
	// +optional
	GracePeriodSeconds *int64 `json:"gracePeriodSeconds,omitempty"`

	// PropagationPolicy determined whether and how garbage collection will be
	// performed. Either this field or OrphanDependents may be set, but not both.
	// The default policy is decided by the existing finalizer set in the
	// metadata.finalizers and the resource-specific default policy.
	// Acceptable values are: 'Orphan' - orphan the dependents; 'Background' -
	// allow the garbage collector to delete the dependents in the background;
	// 'Foreground' - a cascading policy that deletes all dependents in the
	// foreground.
	// +optional
	PropagationPolicy *metav1.DeletionPropagation `json:"propagationPolicy,omitempty"`
}

// MetricSource identifies a Prometheus-compatible metrics endpoint reachable
// from within the cluster.
type MetricSource struct {
	// URL is the base HTTP(S) address of the Prometheus-compatible endpoint
	// (e.g. http://prometheus.monitoring.svc:9090).
	// +kubebuilder:validation:MinLength=1
	URL string `json:"url"`

	// Path is the HTTP path for Prometheus instant queries.
	// Defaults to api/v1/query when empty.
	// +optional
	Path string `json:"path,omitempty"`

	// SecretRef optionally references a Secret containing credentials to
	// authenticate against the endpoint.
	// Supported keys: "token" (bearer), "username"+"password" (basic auth).
	// +optional
	SecretRef *corev1.SecretReference `json:"secretRef,omitempty"`
}

// MetricQuery binds a PromQL instant-query result to a name the Evaluate
// script can reference via the global metrics table (e.g. metrics["errorRate"]).
type MetricQuery struct {
	// Name is the key under which the scalar result is available in the script.
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`

	// Query is a PromQL instant-query expression.
	// +kubebuilder:validation:MinLength=1
	Query string `json:"query"`
}

// LogSource configures fetching container log tails for a candidate resource
// before it is evaluated. Only applies when the ResourceSelector targets Pods;
// ignored (with a warning logged) for any other Kind.
type LogSource struct {
	// Containers restricts which containers' logs are fetched.
	// Empty means every container in the Pod.
	// +optional
	Containers []string `json:"containers,omitempty"`

	// TailLines is the number of most recent log lines fetched per container.
	// +kubebuilder:default:=50
	// +optional
	TailLines *int64 `json:"tailLines,omitempty"`

	// Previous additionally fetches, for every selected container that has
	// restarted (RestartCount > 0), the log of its previous instance. Useful
	// to inspect why a container in CrashLoopBackOff last exited.
	// +kubebuilder:default:=false
	// +optional
	Previous bool `json:"previous,omitempty"`
}

type ResourceSelector struct {
	// Namespace of the resource deployed in the  Cluster.
	// Empty for resources scoped at cluster level.
	// +optional
	Namespace string `json:"namespace,omitempty"`

	// NamespaceSelector is a label selector for namespaces
	// +optional
	NamespaceSelector string `json:"namespaceSelector,omitempty"`

	// Group of the resource deployed in the Cluster.
	Group string `json:"group"`

	// Version of the resource deployed in the Cluster.
	Version string `json:"version"`

	// Kind of the resource deployed in the Cluster.
	// +kubebuilder:validation:MinLength=1
	Kind string `json:"kind"`

	// LabelFilters allows to filter resources based on current labels.
	LabelFilters []libsveltosv1beta1.LabelFilter `json:"labelFilters,omitempty"`

	// Evaluate contains a function "evaluate" in lua language.
	// The function will be passed one of the object selected based on
	// above criteria.
	// Must return struct with field "matching" representing whether
	// object is a match and an optional "message" field.
	// The global metrics table is available when MetricSource is set.
	// The global events table is available when IncludeEvents is set.
	// The global logs (and logsByContainer) table is available when LogSource is set.
	// +optional
	Evaluate string `json:"evaluate,omitempty"`

	// ExcludeDeleted if set (default value), exclude resources marked as
	// deleted. If set to false, k8s-cleaner will consider also resources marked as deleted.
	// This is a pointer so an explicit false is not dropped when the object is
	// serialized: a false that is dropped gets the default value (true) again.
	// +kubebuilder:default:=true
	// +optional
	ExcludeDeleted *bool `json:"excludeDeleted,omitempty"`

	// MetricSource identifies a Prometheus-compatible endpoint to query before
	// evaluating each resource. Results are exposed to the Evaluate script via
	// the global metrics table (e.g. metrics["myQuery"]).
	// +optional
	MetricSource *MetricSource `json:"metricSource,omitempty"`

	// MetricQueries is a list of PromQL instant queries to execute against
	// MetricSource. Each result is a scalar accessible in the Evaluate script
	// via metrics["<name>"].
	// +optional
	MetricQueries []MetricQuery `json:"metricQueries,omitempty"`

	// IncludeEvents, when true, fetches recent Events involving each candidate
	// resource before it is evaluated. Results are exposed to the Evaluate
	// script via the global events table: an array of
	// {reason, message, type, count, lastTimestamp}.
	// +kubebuilder:default:=false
	// +optional
	IncludeEvents bool `json:"includeEvents,omitempty"`

	// LogSource configures fetching container log tails before evaluation.
	// Applies only when this ResourceSelector's Kind is Pod. Results are exposed
	// to the Evaluate script via the global logs table (every selected container's tail
	// concatenated into one string) and logsByContainer table (container name -> tail
	// string).
	// +optional
	LogSource *LogSource `json:"logSource,omitempty"`
}

type ResourcePolicySet struct {
	// ResourceSelectors identifies what resources to select
	ResourceSelectors []ResourceSelector `json:"resourceSelectors"`

	// This field is optional and can be used to specify a Lua function
	// that will be used to further select a subset of the resources that
	// have already been selected using the ResourceSelector field.
	// The function will receive the array of resources selected by ResourceSelectors.
	// If this field is not specified, all resources selected by the ResourceSelector
	// field will be considered.
	// This field allows to perform more complex filtering or selection operations
	// on the resources, looking at all resources together.
	// This can be useful for more sophisticated tasks, such as identifying resources
	// that are related to each other or that have similar properties.
	AggregatedSelection string `json:"aggregatedSelection,omitempty"`
}

// NotificationType specifies different type of notifications
// +kubebuilder:validation:Enum:=CleanerReport;Slack;Webex;Discord;Teams;SMTP;Telegram;Event
type NotificationType string

const (
	// NotificationTypeCleanerReport refers to generating a CleanerReport instance
	NotificationTypeCleanerReport = NotificationType("CleanerReport")

	// NotificationTypeSlack refers to generating a Slack message
	NotificationTypeSlack = NotificationType("Slack")

	// NotificationTypeWebex refers to generating a Webex message
	NotificationTypeWebex = NotificationType("Webex")

	// NotificationTypeDiscord refers to generating a Discord message
	NotificationTypeDiscord = NotificationType("Discord")

	// NotificationTypeTeams refers to generating a Teams message
	NotificationTypeTeams = NotificationType("Teams")

	// NotificationTypeSMTP refers to sending an email
	NotificationTypeSMTP = NotificationType("SMTP")

	// NotificationTypeTelegram refers to sending a Telegram message
	NotificationTypeTelegram = NotificationType("Telegram")

	// NotificationTypeEvent refers to generating a Kubernetes event
	NotificationTypeEvent = NotificationType("Event")
)

type Notification struct {
	// Name of the notification check.
	// Must be a DNS_LABEL and unique within the Cleaner.
	Name string `json:"name" protobuf:"bytes,1,opt,name=name"`

	// NotificationType specifies the type of notification
	Type NotificationType `json:"type"`

	// NotificationRef is a reference to a notification-specific resource that holds
	// the details for the notification.
	// +optional
	NotificationRef *corev1.ObjectReference `json:"notificationRef,omitempty"`
}

// CleanerSpec defines the desired state of Cleaner
type CleanerSpec struct {
	// ResourcePolicySet identifies a group of resources
	ResourcePolicySet ResourcePolicySet `json:"resourcePolicySet"`

	// Action indicates the action to take on selected object. Default action
	// is to delete object. If set to transform, the transform function
	// will be invoked and then object will be updated.
	// +kubebuilder:default:=Delete
	Action Action `json:"action,omitempty"`

	// DeleteOption is some configuration that modifies options for a delete request.
	// This will be used only when action is delete
	// +optional
	DeleteOptions *DeleteOptions `json:"deleteOptions,omitempty"`

	// Transform contains a function "transform" in lua language.
	// When Action is set to *Transform*, this function will be invoked
	// and be passed one of the object selected based on
	// above criteria.
	// Must the new object that will be applied
	// +optional
	Transform string `json:"transform,omitempty"`

	// Schedule in Cron format, see https://en.wikipedia.org/wiki/Cron.
	Schedule string `json:"schedule"`

	// Suspend tells the controller to stop running this Cleaner. While true, no
	// scheduled or on-demand run starts and runs still waiting in the queue are
	// dropped, whatever the Action (Scan included). A run already executing is
	// not interrupted. Setting it back to false resumes the schedule from the
	// next scheduled time: runs missed while suspended are not replayed.
	// +optional
	Suspend bool `json:"suspend,omitempty"`

	// Optional deadline in seconds for starting the job if it misses scheduled
	// time for any reason.  Missed jobs executions will be counted as failed ones.
	// +optional
	StartingDeadlineSeconds *int64 `json:"startingDeadlineSeconds,omitempty"`

	// Notification is a list of source of events to evaluate.
	// +patchMergeKey=name
	// +patchStrategy=merge,retainKeys
	// +listType=map
	// +listMapKey=name
	// +optional
	Notifications []Notification `json:"notifications,omitempty" patchStrategy:"merge" patchMergeKey:"name"`

	// StoreResources will store full resources in this directory.
	// Must be a volume where Cleaner can dump all matching resources.
	// +optional
	StoreResourcePath string `json:"storeResourcePath,omitempty"`

	// OccurrenceThreshold specifies how many consecutive times a resource must
	// be identified as a match before the Action is taken or Notifications are sent.
	// k8s-cleaner tracks these occurrences in an internal registry to ensure
	// counters are reset if a resource becomes healthy between scans.
	// +kubebuilder:default:=1
	// +optional
	OccurrenceThreshold int `json:"occurrenceThreshold,omitempty"`

	// BlastRadiusLimit, when set, aborts Delete/Transform actions if the number of
	// matching resources exceeds the configured limit. This does not apply when
	// Action is Scan. Matching resources are still reported via Notifications and
	// StoreResourcePath so the run can be inspected.
	// +optional
	BlastRadiusLimit *BlastRadiusLimit `json:"blastRadiusLimit,omitempty"`

	// Rollback, when set, captures the pre-action state of resources affected by
	// a Delete or Transform action, so the most recent execution can be reverted.
	// Capturing this state requires a CleanerReport Notification to also be
	// configured, since captured resources are persisted on the Report instance.
	// +optional
	Rollback *RollbackOptions `json:"rollback,omitempty"`
}

// BlastRadiusLimit caps how many resources a single Cleaner run is allowed to
// affect. If both MaxCount and MaxPercentage are set, exceeding either aborts
// the run.
type BlastRadiusLimit struct {
	// MaxCount aborts the run if more than this many resources match.
	// +optional
	MaxCount *int `json:"maxCount,omitempty"`

	// MaxPercentage aborts the run if the matching resources are more than this
	// percentage of all resources considered by the ResourceSelectors (i.e., before
	// label/Lua filtering narrows them down).
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=100
	// +optional
	MaxPercentage *int `json:"maxPercentage,omitempty"`
}

// RollbackStorage specifies where Cleaner persists the pre-action state of a
// resource so it can later be rolled back.
// +kubebuilder:validation:Enum:=Report
type RollbackStorage string

const (
	// RollbackStorageReport stores the pre-action resource inline in the
	// Report instance, in ResourceInfo.FullResource.
	RollbackStorageReport = RollbackStorage("Report")
)

// RollbackOptions configures rollback capture for a Cleaner.
type RollbackOptions struct {
	// Storage indicates where captured resources are persisted for rollback.
	// +kubebuilder:default:=Report
	// +optional
	Storage RollbackStorage `json:"storage,omitempty"`
}

// CleanerStatus defines the observed state of Cleaner
type CleanerStatus struct {
	// Information when next snapshot is scheduled
	// +optional
	NextScheduleTime *metav1.Time `json:"nextScheduleTime,omitempty"`

	// Information when was the last time a snapshot was successfully scheduled.
	// +optional
	LastRunTime *metav1.Time `json:"lastRunTime,omitempty"`

	// FailureMessage provides more information about the error, if
	// any occurred
	FailureMessage *string `json:"failureMessage,omitempty"`
}

//+kubebuilder:object:root=true
//+kubebuilder:resource:path=cleaners,scope=Cluster
//+kubebuilder:subresource:status
//+kubebuilder:printcolumn:name="Action",type="string",JSONPath=".spec.action"
//+kubebuilder:printcolumn:name="Schedule",type="string",JSONPath=".spec.schedule"
//+kubebuilder:printcolumn:name="Suspend",type="boolean",JSONPath=".spec.suspend"
//+kubebuilder:printcolumn:name="Last Run",type="date",JSONPath=".status.lastRunTime"
//+kubebuilder:printcolumn:name="Next Run",type="string",JSONPath=".status.nextScheduleTime"
//+kubebuilder:printcolumn:name="Age",type="date",JSONPath=".metadata.creationTimestamp"
//+kubebuilder:printcolumn:name="Failure",type="string",JSONPath=".status.failureMessage",priority=1

// Cleaner is the Schema for the cleaners API
type Cleaner struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   CleanerSpec   `json:"spec,omitempty"`
	Status CleanerStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// CleanerList contains a list of Cleaner
type CleanerList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []Cleaner `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(scheme *runtime.Scheme) error {
		scheme.AddKnownTypes(GroupVersion,
			&Cleaner{},
			&CleanerList{},
		)
		return nil
	})
}
