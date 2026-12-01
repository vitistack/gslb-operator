{{/*
Expand the name of the chart.
*/}}
{{- define "gslb-operator.name" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Create a default fully qualified app name.
*/}}
{{- define "gslb-operator.fullname" -}}
{{- if .Values.fullnameOverride }}
{{- .Values.fullnameOverride | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- $name := default .Chart.Name .Values.nameOverride }}
{{- if contains $name .Release.Name }}
{{- .Release.Name | trunc 63 | trimSuffix "-" }}
{{- else }}
{{- printf "%s-%s" .Release.Name $name | trunc 63 | trimSuffix "-" }}
{{- end }}
{{- end }}
{{- end }}

{{/*
Create chart name and version as used by the chart label.
*/}}
{{- define "gslb-operator.chart" -}}
{{- printf "%s-%s" .Chart.Name .Chart.Version | replace "+" "_" | trunc 63 | trimSuffix "-" }}
{{- end }}

{{/*
Common labels - Standard Kubernetes recommended labels
Includes app.kubernetes.io/* labels with sensible defaults
*/}}
{{- define "gslb-operator.labels" -}}
helm.sh/chart: {{ include "gslb-operator.chart" . }}
{{ include "gslb-operator.selectorLabels" . }}
app.kubernetes.io/managed-by: {{ .Release.Service | quote }}
{{- if .Chart.AppVersion }}
app.kubernetes.io/version: {{ .Chart.AppVersion | quote }}
{{- end }}
{{- end }}

{{/*
Selector labels - Used by services and network policies
*/}}
{{- define "gslb-operator.selectorLabels" -}}
app.kubernetes.io/name: {{ include "gslb-operator.name" . }}
app.kubernetes.io/instance: {{ .Release.Name }}
{{- end }}
