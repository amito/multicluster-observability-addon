package virtualization

const utilizationInfoQuery = vmInfoStatusExpr

// All utilization queries append statusFilterJoin, which is a zero-add PromQL
// join ("+on(...) group_left()(0*(...))") defined in vm-inventory-queries.go.
// This inner-joins each series to the $status selection without altering
// numeric values, so queries like utilizationCPUUsageQuery retain their unit.
const utilizationCPUUsageQuery = `sum by (cluster,namespace,name)(rate(kubevirt_vmi_cpu_usage_seconds_total{cluster=~"$cluster", name=~"$name", namespace=~"$namespace"}[10m]))` + statusFilterJoin + osacTenantJoin

const utilizationAllocatedVCPUQuery = allocatedCPUMultiVMExpr + statusFilterJoin + osacTenantJoin

const utilizationCPUUsagePercentQuery = `(sum by (cluster,namespace,name)(rate(kubevirt_vmi_cpu_usage_seconds_total{cluster=~"$cluster", name=~"$name", namespace=~"$namespace"}[10m]))>0) / ` + allocatedCPUMultiVMExpr + statusFilterJoin + osacTenantJoin

const utilizationMemoryUsageQuery = `avg by (cluster,namespace,name) (avg_over_time(kubevirt_vmi_memory_used_bytes{cluster=~"$cluster",namespace=~"$namespace", name=~"$name"}[10m]))` + statusFilterJoin + osacTenantJoin

const utilizationAllocatedMemoryQuery = allocatedMemoryMultiVMExpr + statusFilterJoin + osacTenantJoin

const utilizationMemoryUsagePercentQuery = `(avg by (cluster,namespace,name) (avg_over_time(kubevirt_vmi_memory_used_bytes{cluster=~"$cluster",namespace=~"$namespace", name=~"$name"}[10m]))) / ` + allocatedMemoryMultiVMExpr + statusFilterJoin + osacTenantJoin

const utilizationNetworkTrafficQuery = `sum by (cluster,namespace,name)(rate(kubevirt_vmi_network_transmit_bytes_total{cluster=~"$cluster", name=~"$name", namespace=~"$namespace"}[10m]) + rate(kubevirt_vmi_network_receive_bytes_total{cluster=~"$cluster", name=~"$name", namespace=~"$namespace"}[10m]))` + statusFilterJoin + osacTenantJoin

const utilizationStorageTrafficQuery = `sum by (cluster, namespace, name)(rate(kubevirt_vmi_storage_read_traffic_bytes_total{cluster=~"$cluster", name=~"$name", namespace=~"$namespace"}[10m]) + rate(kubevirt_vmi_storage_write_traffic_bytes_total{cluster=~"$cluster", name=~"$name", namespace=~"$namespace"}[10m]))` + statusFilterJoin + osacTenantJoin

const utilizationStorageIOPsQuery = `sum by (cluster,namespace,name) (rate(kubevirt_vmi_storage_iops_read_total{cluster=~"$cluster", name=~"$name", namespace=~"$namespace"}[10m]) + rate(kubevirt_vmi_storage_iops_write_total{cluster=~"$cluster", name=~"$name", namespace=~"$namespace"}[10m]))` + statusFilterJoin + osacTenantJoin

const utilizationCPUDelayQuery = `sum by (cluster,namespace,name) (rate(kubevirt_vmi_vcpu_delay_seconds_total{cluster=~"$cluster", name=~"$name", namespace=~"$namespace"}[10m]))` + statusFilterJoin + osacTenantJoin

const utilizationCPUDelayPercentQuery = `(sum by (name, namespace, cluster)(rate(kubevirt_vmi_vcpu_delay_seconds_total{cluster=~"$cluster", name=~"$name", namespace=~"$namespace"}[10m]))>0) / ` + allocatedCPUMultiVMExpr + statusFilterJoin + osacTenantJoin

const utilizationCPUIOWaitQuery = `sum by (cluster,namespace,name)(rate(kubevirt_vmi_vcpu_wait_seconds_total{cluster=~"$cluster", name=~"$name", namespace=~"$namespace"}[10m]))` + statusFilterJoin + osacTenantJoin

const utilizationMemorySwapQuery = `sum by (cluster,namespace,name) (avg_over_time(kubevirt_vmi_memory_swap_in_traffic_bytes{cluster=~"$cluster", name=~"$name", namespace=~"$namespace"}[10m]) + avg_over_time(kubevirt_vmi_memory_swap_out_traffic_bytes{cluster=~"$cluster", name=~"$name", namespace=~"$namespace"}[10m]))` + statusFilterJoin + osacTenantJoin

const utilizationFSCapacityQuery = `avg by (cluster, namespace, name) (avg_over_time(kubevirt_vmi_filesystem_capacity_bytes{cluster=~"$cluster", name=~"$name", namespace=~"$namespace"}[10m]))` + statusFilterJoin + osacTenantJoin

const utilizationFSUsageQuery = `avg by (cluster, namespace, name) (avg_over_time(kubevirt_vmi_filesystem_used_bytes{cluster=~"$cluster", name=~"$name", namespace=~"$namespace"}[10m]))` + statusFilterJoin + osacTenantJoin

const utilizationFSUsageMaxPercentQuery = `max by (cluster, namespace, name) (
  (max by (cluster, namespace, name, disk_name) (avg_over_time(kubevirt_vmi_filesystem_used_bytes{cluster=~"$cluster", name=~"$name", namespace=~"$namespace"}[10m])))
  /
  (max by (cluster, namespace, name, disk_name) (avg_over_time(kubevirt_vmi_filesystem_capacity_bytes{cluster=~"$cluster", name=~"$name", namespace=~"$namespace"}[10m])))
)` + statusFilterJoin + osacTenantJoin

// utilizationGuestAgentQuery reports 1 for VMIs whose QEMU guest agent has
// reported guest OS info, rendered as the Guest Agent "Reporting" indicator.
// kubevirt_vmi_info.guest_os_name is populated only from agent-reported data
// and works for both Linux and Windows guests; see inventoryGuestAgentQuery.
const utilizationGuestAgentQuery = `sum by (cluster, namespace, name)(kubevirt_vmi_info{cluster=~"$cluster", namespace=~"$namespace", name=~"$name", guest_os_name!=""})` + statusFilterJoin + osacTenantJoin
