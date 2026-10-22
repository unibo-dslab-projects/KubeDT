package v1

import (
	"fmt"

	v1batch "k8s.io/api/batch/v1"
	v1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
)

// +kubebuilder:validation:Enum=MQTT;Custom;CustomPolling;HTTPPolling
type Protocol string

const (
	ProtocolMQTT          Protocol = "MQTT"
	ProtocolCustom        Protocol = "Custom"
	ProtocolCustomPolling Protocol = "CustomPolling"
	ProtocolHTTPPolling   Protocol = "HTTPPolling"
)

func (p Protocol) IsBatch() bool {
	switch p {
	case ProtocolCustomPolling, ProtocolHTTPPolling:
		return true
	case ProtocolCustom, ProtocolMQTT:
		return false
	default:
		panic("Unknown protocol")
	}
}

type StringOrKeyRef struct {
	// +optional
	Value *string `json:"value,omitempty"`
	// +optional
	SecretKeyRef *v1.SecretKeySelector `json:"secretKeyRef,omitempty" protobuf:"bytes,4,opt,name=secretKeyRef"`
}

// Resolve returns the value, reading it from its Secret if it is a reference. A missing Secret or
// key is an error: silently going on without the value would, e.g., deploy a Source without its
// credentials. A nil StringOrKeyRef, or one without a value, resolves to nil.
func (s *StringOrKeyRef) Resolve(getSecret func(secretName string) (*v1.Secret, error)) (*string, error) {
	if s == nil {
		return nil, nil
	}
	if ref := s.SecretKeyRef; ref != nil {
		secret, err := getSecret(ref.Name)
		if err != nil {
			if ref.Optional != nil && *ref.Optional && apierrors.IsNotFound(err) {
				return nil, nil
			}
			return nil, fmt.Errorf("reading Secret %s: %w", ref.Name, err)
		}
		data, ok := secret.Data[ref.Key]
		if !ok {
			if ref.Optional != nil && *ref.Optional {
				return nil, nil
			}
			return nil, fmt.Errorf("secret %s has no key %s", ref.Name, ref.Key)
		}
		value := string(data)
		return &value, nil
	}
	return s.Value, nil
}

type CronJobSpec struct {

	// The schedule in Cron format, see https://en.wikipedia.org/wiki/Cron.
	Schedule string `json:"schedule" protobuf:"bytes,1,opt,name=schedule"`

	// The time zone name for the given schedule, see https://en.wikipedia.org/wiki/List_of_tz_database_time_zones.
	// If not specified, this will default to the time zone of the kube-controller-manager process.
	// The set of valid time zone names and the time zone offset is loaded from the system-wide time zone
	// database by the API server during CronJob validation and the controller manager during execution.
	// If no system-wide time zone database can be found a bundled version of the database is used instead.
	// If the time zone name becomes invalid during the lifetime of a CronJob or due to a change in host
	// configuration, the controller will stop creating new new Jobs and will create a system event with the
	// reason UnknownTimeZone.
	// More information can be found in https://kubernetes.io/docs/concepts/workloads/controllers/cron-jobs/#time-zones
	// +optional
	TimeZone *string `json:"timeZone,omitempty" protobuf:"bytes,8,opt,name=timeZone"`

	// Optional deadline in seconds for starting the job if it misses scheduled
	// time for any reason.  Missed jobs executions will be counted as failed ones.
	// +optional
	StartingDeadlineSeconds *int64 `json:"startingDeadlineSeconds,omitempty" protobuf:"varint,2,opt,name=startingDeadlineSeconds"`

	// Specifies how to treat concurrent executions of a Job.
	// Valid values are:
	//
	// - "Allow" (default): allows CronJobs to run concurrently;
	// - "Forbid": forbids concurrent runs, skipping next run if previous run hasn't finished yet;
	// - "Replace": cancels currently running job and replaces it with a new one
	// +optional
	ConcurrencyPolicy v1batch.ConcurrencyPolicy `json:"concurrencyPolicy,omitempty" protobuf:"bytes,3,opt,name=concurrencyPolicy,casttype=ConcurrencyPolicy"`

	// This flag tells the controller to suspend subsequent executions, it does
	// not apply to already started executions.  Defaults to false.
	// +optional
	Suspend *bool `json:"suspend,omitempty" protobuf:"varint,4,opt,name=suspend"`

	// The number of successful finished jobs to retain. Value must be non-negative integer.
	// Defaults to 3.
	// +optional
	SuccessfulJobsHistoryLimit *int32 `json:"successfulJobsHistoryLimit,omitempty" protobuf:"varint,6,opt,name=successfulJobsHistoryLimit"`

	// The number of failed finished jobs to retain. Value must be non-negative integer.
	// Defaults to 1.
	// +optional
	FailedJobsHistoryLimit *int32 `json:"failedJobsHistoryLimit,omitempty" protobuf:"varint,7,opt,name=failedJobsHistoryLimit"`
}

type ConnectionOptions struct {
	Host string `json:"host"`
	// +optional
	Username *StringOrKeyRef `json:"username,omitempty"`
	// +optional
	Password *StringOrKeyRef `json:"password,omitempty"`
	// +optional
	MqttOptions *MqttConnectionOptions `json:"mqttOptions,omitempty"`
	// +optional
	CustomPodSpec *v1.PodTemplateSpec `json:"customPodSpec,omitempty"`
	// +optional
	JobSpec *CronJobSpec `json:"jobSpec,omitempty"`
	// +optional
	CustomJobSpec *v1batch.JobTemplateSpec `json:"customJobSpec,omitempty"`
	// +optional
	HttpPollingOptions *HttpPollingConnectionOptions `json:"httpPollingOptions,omitempty"`
}

type MqttConnectionOptions struct {
	Topic string `json:"topic"`
}

type HttpPollingConnectionOptions struct {
	// +optional
	Headers map[string]string `json:"headers,omitempty"`
}
