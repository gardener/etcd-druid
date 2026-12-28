// SPDX-FileCopyrightText: Contributors to the Gardener project
//
// SPDX-License-Identifier: Apache-2.0

package configmap

import (
	"fmt"
	"strconv"
	"strings"

	druidapicommon "github.com/gardener/etcd-druid/api/common"
	druidconfigv1alpha1 "github.com/gardener/etcd-druid/api/config/v1alpha1"
	druidv1alpha1 "github.com/gardener/etcd-druid/api/core/v1alpha1"
	"github.com/gardener/etcd-druid/internal/common"

	"k8s.io/utils/ptr"
)

// default values
const (
	defaultDBQuotaBytes            = int64(8 * 1024 * 1024 * 1024) // 8Gi
	defaultAutoCompactionRetention = "15m"
	defaultInitialClusterToken     = "etcd-cluster"
	defaultInitialClusterState     = "new"
	// For more information refer to https://etcd.io/docs/v3.4/op-guide/maintenance/#raft-log-retention
	defaultSnapshotCount   = int64(10000)
	advertiseURLTypePeer   = "peer"
	advertiseURLTypeClient = "client"

	// Note: Although etcd v3.5.x defaults `--backend-bbolt-freelist-type` to "map", etcd-druid default to "array"
	// because for "map", it has been observed to cause significant increase in total database size.
	// The "array" freelist type is more space-efficient for the small databases (a few GBs) clusters.
	// Please refer to this issue for more info: https://github.com/gardener/etcd-druid/issues/1373
	defaultBboltFreeListType druidv1alpha1.BboltFreelistType = druidv1alpha1.BboltFreelistArray
)

var (
	defaultDataDir = fmt.Sprintf("%s/new.etcd", common.VolumeMountPathEtcdData)
)

type etcdConfig struct {
	Name                    string                       `json:"name"`
	DataDir                 string                       `json:"data-dir"`
	Metrics                 druidv1alpha1.MetricsLevel   `json:"metrics"`
	SnapshotCount           int64                        `json:"snapshot-count"`
	EnableGRPCGateway       bool                         `json:"enable-grpc-gateway"`
	QuotaBackendBytes       int64                        `json:"quota-backend-bytes"`
	InitialClusterToken     string                       `json:"initial-cluster-token"`
	InitialClusterState     string                       `json:"initial-cluster-state"`
	InitialCluster          string                       `json:"initial-cluster"`
	AutoCompactionMode      druidv1alpha1.CompactionMode `json:"auto-compaction-mode"`
	AutoCompactionRetention string                       `json:"auto-compaction-retention"`
	ListenPeerUrls          string                       `json:"listen-peer-urls"`
	ListenClientUrls        string                       `json:"listen-client-urls"`
	AdvertisePeerUrls       map[string][]string          `json:"initial-advertise-peer-urls"`
	AdvertiseClientUrls     map[string][]string          `json:"advertise-client-urls"`
	ListenMetricsUrls       string                       `json:"listen-metrics-urls,omitempty"`
	ClientSecurity          *securityConfig              `json:"client-transport-security,omitempty"`
	PeerSecurity            *securityConfig              `json:"peer-transport-security,omitempty"`
	MemberNamePrefix        string                       `json:"member-name-prefix,omitempty"`
	//TODO: (@Shreyas-s14): remove this field once etcd 3.5.26 is the minimum supported version.
	NextClusterVersionCompatible bool                            `json:"next-cluster-version-compatible,omitempty"`
	BackendBboltFreelistType     druidv1alpha1.BboltFreelistType `json:"backend-bbolt-freelist-type,omitempty"`
}

type securityConfig struct {
	CertFile       string `json:"cert-file,omitempty"`
	KeyFile        string `json:"key-file,omitempty"`
	ClientCertAuth bool   `json:"client-cert-auth,omitempty"`
	TrustedCAFile  string `json:"trusted-ca-file,omitempty"`
	AutoTLS        bool   `json:"auto-tls"`
	// SkipClientSANVerification mirrors etcd v3.6 embed.securityConfig's
	// `skip-client-san-verification` field — see
	// https://github.com/etcd-io/etcd/blob/release-3.6/server/embed/config.go#L485.
	// Only meaningful for the peer security block (peer-transport-security);
	// the client block leaves it zero so the field is omitted via omitempty.
	SkipClientSANVerification bool `json:"skip-client-san-verification,omitempty"`
}

func createEtcdConfig(etcd *druidv1alpha1.Etcd) *etcdConfig {
	clientScheme, clientSecurityConfig := getSchemeAndSecurityConfig(etcd.Spec.Etcd.ClientUrlTLS, common.VolumeMountPathEtcdCA, common.VolumeMountPathEtcdServerTLS)
	var peerTLS *druidv1alpha1.TLSConfig
	if etcd.Spec.Etcd.PeerUrlTLS != nil {
		peerTLS = &etcd.Spec.Etcd.PeerUrlTLS.TLSConfig
	}
	peerScheme, peerSecurityConfig := getSchemeAndSecurityConfig(peerTLS, common.VolumeMountPathEtcdPeerCA, common.VolumeMountPathEtcdPeerServerTLS)
	peerSvcName := druidv1alpha1.GetPeerServiceName(etcd.ObjectMeta)
	cfg := &etcdConfig{
		Name:                         "etcd-config",
		DataDir:                      defaultDataDir,
		Metrics:                      ptr.Deref(etcd.Spec.Etcd.Metrics, druidv1alpha1.Basic),
		SnapshotCount:                getSnapshotCount(etcd),
		EnableGRPCGateway:            ptr.Deref(etcd.Spec.Etcd.EnableGRPCGateway, false),
		QuotaBackendBytes:            getDBQuotaBytes(etcd),
		InitialClusterToken:          defaultInitialClusterToken,
		InitialClusterState:          defaultInitialClusterState,
		InitialCluster:               prepareInitialCluster(etcd, peerScheme),
		AutoCompactionMode:           ptr.Deref(etcd.Spec.Common.AutoCompactionMode, druidv1alpha1.Periodic),
		AutoCompactionRetention:      ptr.Deref(etcd.Spec.Common.AutoCompactionRetention, defaultAutoCompactionRetention),
		ListenPeerUrls:               fmt.Sprintf("%s://0.0.0.0:%d", peerScheme, ptr.Deref(etcd.Spec.Etcd.ServerPort, common.DefaultPortEtcdPeer)),
		ListenClientUrls:             fmt.Sprintf("%s://0.0.0.0:%d", clientScheme, ptr.Deref(etcd.Spec.Etcd.ClientPort, druidapicommon.DefaultPortEtcdClient)),
		AdvertisePeerUrls:            getAdvertiseURLs(etcd, advertiseURLTypePeer, peerScheme, peerSvcName),
		AdvertiseClientUrls:          getAdvertiseURLs(etcd, advertiseURLTypeClient, clientScheme, peerSvcName),
		NextClusterVersionCompatible: true,
	}
	if len(etcd.Spec.Etcd.ListenMetricsURLs) > 0 {
		cfg.ListenMetricsUrls = strings.Join(etcd.Spec.Etcd.ListenMetricsURLs, ",")
	}
	cfg.PeerSecurity = peerSecurityConfig
	cfg.ClientSecurity = clientSecurityConfig
	if etcd.Spec.Etcd.PeerUrlTLS != nil && cfg.PeerSecurity != nil &&
		ptr.Deref(etcd.Spec.Etcd.PeerUrlTLS.SkipClientSANVerification, false) {
		cfg.PeerSecurity.SkipClientSANVerification = true
	}
	if etcd.Spec.MemberNamePrefix != nil {
		cfg.MemberNamePrefix = *etcd.Spec.MemberNamePrefix
	}
	if druidconfigv1alpha1.DefaultFeatureGates.IsEnabled(druidconfigv1alpha1.UpgradeEtcdVersion) {
		cfg.BackendBboltFreelistType = ptr.Deref(etcd.Spec.Etcd.BackendBboltFreelistType, defaultBboltFreeListType)
	}

	return cfg
}

func getSnapshotCount(etcd *druidv1alpha1.Etcd) int64 {
	if etcd.Spec.Etcd.SnapshotCount != nil {
		return *etcd.Spec.Etcd.SnapshotCount
	}
	return defaultSnapshotCount
}

func getDBQuotaBytes(etcd *druidv1alpha1.Etcd) int64 {
	if etcd.Spec.Etcd.Quota != nil {
		return etcd.Spec.Etcd.Quota.Value()
	}
	return defaultDBQuotaBytes
}

func getSchemeAndSecurityConfig(tlsConfig *druidv1alpha1.TLSConfig, caPath, serverTLSPath string) (string, *securityConfig) {
	if tlsConfig != nil {
		const defaultTLSCASecretKey = "ca.crt"
		return "https", &securityConfig{
			CertFile:       fmt.Sprintf("%s/tls.crt", serverTLSPath),
			KeyFile:        fmt.Sprintf("%s/tls.key", serverTLSPath),
			ClientCertAuth: true,
			TrustedCAFile:  fmt.Sprintf("%s/%s", caPath, ptr.Deref(tlsConfig.TLSCASecretRef.DataKey, defaultTLSCASecretKey)),
			AutoTLS:        false,
		}
	}
	return "http", nil
}

func prepareInitialCluster(etcd *druidv1alpha1.Etcd, peerScheme string) string {
	domainName := fmt.Sprintf("%s.%s.%s", druidv1alpha1.GetPeerServiceName(etcd.ObjectMeta), etcd.Namespace, "svc")
	serverPort := strconv.Itoa(int(ptr.Deref(etcd.Spec.Etcd.ServerPort, common.DefaultPortEtcdPeer)))
	builder := strings.Builder{}

	if druidv1alpha1.ArePodsManagedByEtcdDruid(etcd) {
		for i := range int(etcd.Spec.Replicas) {
			podName := druidv1alpha1.GetOrdinalPodName(etcd.ObjectMeta, i)
			memberName := druidv1alpha1.GetMemberName(etcd.Spec.MemberNamePrefix, podName)
			additionalURLs, overrideDefault := druidv1alpha1.GetAdditionalAdvertisePeerURLs(etcd, podName)
			if !overrideDefault {
				fmt.Fprintf(&builder, "%s=%s://%s.%s:%s,", memberName, peerScheme, podName, domainName, serverPort)
			}
			for _, url := range additionalURLs {
				fmt.Fprintf(&builder, "%s=%s,", memberName, url)
			}
		}
	} else if druidv1alpha1.IsEndpointsDiscoveryEnabled(etcd) {
		// Use a localhost placeholder; backup-restore builds the initial cluster from the ENDPOINTS file.
		memberName := fmt.Sprintf("%s-local", etcd.Name)
		fmt.Fprintf(&builder, "%s=%s://localhost:%s", memberName, peerScheme, serverPort)
	} else {
		for _, memberAddress := range druidv1alpha1.GetExternallyManagedMemberAddresses(etcd) {
			memberName := druidv1alpha1.GetMemberNameFromAddress(etcd, memberAddress)
			fmt.Fprintf(&builder, "%s=%s://%s:%s,", memberName, peerScheme, memberAddress, serverPort)
		}
	}

	if etcd.Spec.Etcd.BootstrapWithExistingCluster != nil {
		for _, member := range etcd.Spec.Etcd.BootstrapWithExistingCluster.Members {
			for _, peerURL := range member.PeerURLs {
				fmt.Fprintf(&builder, "%s=%s,", member.Name, peerURL)
			}
		}
	}
	return strings.Trim(builder.String(), ",")
}

func getAdvertiseURLs(etcd *druidv1alpha1.Etcd, advertiseURLType, scheme, peerSvcName string) map[string][]string {
	var port int32
	switch advertiseURLType {
	case advertiseURLTypePeer:
		port = ptr.Deref(etcd.Spec.Etcd.ServerPort, common.DefaultPortEtcdPeer)
	case advertiseURLTypeClient:
		port = ptr.Deref(etcd.Spec.Etcd.ClientPort, druidapicommon.DefaultPortEtcdClient)
	default:
		return nil
	}
	advUrlsMap := make(map[string][]string)

	if druidv1alpha1.ArePodsManagedByEtcdDruid(etcd) {
		// Headless service is created by etcd-druid, so we can use the DNS names of the pods.
		domainName := fmt.Sprintf("%s.%s.%s", peerSvcName, etcd.Namespace, "svc")
		for i := range int(etcd.Spec.Replicas) {
			podName := druidv1alpha1.GetOrdinalPodName(etcd.ObjectMeta, i)
			memberName := druidv1alpha1.GetMemberName(etcd.Spec.MemberNamePrefix, podName)
			defaultURL := fmt.Sprintf("%s://%s.%s:%d", scheme, podName, domainName, port)

			var additionalURLs []string
			var overrideDefault bool
			if advertiseURLType == advertiseURLTypeClient {
				additionalURLs, overrideDefault = druidv1alpha1.GetAdditionalAdvertiseClientURLs(etcd, podName)
			} else {
				additionalURLs, overrideDefault = druidv1alpha1.GetAdditionalAdvertisePeerURLs(etcd, podName)
			}
			urls := make([]string, 0, len(additionalURLs)+1)
			if !overrideDefault {
				urls = append(urls, defaultURL)
			}
			urls = append(urls, additionalURLs...)
			advUrlsMap[memberName] = urls
		}
	} else if druidv1alpha1.IsEndpointsDiscoveryEnabled(etcd) {
		// Use localhost placeholders; backup-restore populates member URLs from the ENDPOINTS file.
		memberName := fmt.Sprintf("%s-local", etcd.Name)
		advUrlsMap[memberName] = []string{fmt.Sprintf("%s://localhost:%d", scheme, port)}
	} else {
		// For externally managed members, addresses are provided explicitly via
		// spec.etcd.externallyManagedMembers.addresses. additionalAdvertisedURLs is
		// not applied here because external members are already reachable at their
		// configured addresses and do not use the internal headless service DNS.
		for _, memberAddress := range druidv1alpha1.GetExternallyManagedMemberAddresses(etcd) {
			memberName := druidv1alpha1.GetMemberNameFromAddress(etcd, memberAddress)
			advUrlsMap[memberName] = []string{fmt.Sprintf("%s://%s:%d", scheme, memberAddress, port)}
		}
	}

	return advUrlsMap
}
