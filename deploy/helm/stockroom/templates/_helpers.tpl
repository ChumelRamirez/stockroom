{{/* Standard labels every object gets, so `kubectl get all -l app.kubernetes.io/instance=<release>` finds them. */}}
{{- define "stockroom.labels" -}}
app.kubernetes.io/part-of: stockroom
app.kubernetes.io/instance: {{ .Release.Name }}
app.kubernetes.io/managed-by: {{ .Release.Service }}
helm.sh/chart: {{ .Chart.Name }}-{{ .Chart.Version }}
{{- end }}

{{/* Selector labels for one component. These must never change after install. */}}
{{- define "stockroom.selector" -}}
app.kubernetes.io/name: {{ .component }}
app.kubernetes.io/instance: {{ .root.Release.Name }}
{{- end }}

{{- define "stockroom.fullname" -}}
{{ .root.Release.Name }}-{{ .component }}
{{- end }}

{{- define "stockroom.image" -}}
{{ .root.Values.image.registry }}/stockroom-{{ .name }}:{{ .root.Values.image.tag }}
{{- end }}

{{- define "stockroom.mongoHost" -}}
{{ .Release.Name }}-mongodb-0.{{ .Release.Name }}-mongodb
{{- end }}
