/*
Copyright 2026 The Homeplane Authors.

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

// Package providerconfig sets up the ProviderConfig controllers every
// homeplane provider runs identically; only the provider's v1alpha1
// types differ. A provider passes its Kinds once instead of copying the
// 80-line config controller.
package providerconfig

import (
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/crossplane/crossplane-runtime/v2/pkg/controller"
	"github.com/crossplane/crossplane-runtime/v2/pkg/event"
	"github.com/crossplane/crossplane-runtime/v2/pkg/ratelimiter"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reconciler/providerconfig"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// Kinds names a provider's ProviderConfig types: object instances for
// the controller-runtime watches, GroupVersionKinds for the crossplane
// reconciler, and the usage kind names recorded on usages.
type Kinds struct {
	// ProviderConfig is an empty instance of the namespaced
	// ProviderConfig type, e.g. &v1alpha1.ProviderConfig{}.
	ProviderConfig client.Object
	// ClusterProviderConfig is an empty instance of the cluster-scoped
	// type, e.g. &v1alpha1.ClusterProviderConfig{}.
	ClusterProviderConfig client.Object
	// ProviderConfigUsage is an empty instance of the usage type,
	// e.g. &v1alpha1.ProviderConfigUsage{}.
	ProviderConfigUsage client.Object

	// ProviderConfigGroupKind / ClusterProviderConfigGroupKind are the
	// schema.GroupKind strings used for the controller names, e.g.
	// v1alpha1.ProviderConfigGroupKind.
	ProviderConfigGroupKind        string
	ClusterProviderConfigGroupKind string

	// ProviderConfigKind / ClusterProviderConfigKind are the kind names
	// recorded on usages, e.g. v1alpha1.ProviderConfigKind.
	ProviderConfigKind        string
	ClusterProviderConfigKind string

	// GroupVersionKinds of the config, usage, and usage-list types.
	ProviderConfigGroupVersionKind          schema.GroupVersionKind
	ClusterProviderConfigGroupVersionKind   schema.GroupVersionKind
	ProviderConfigUsageGroupVersionKind     schema.GroupVersionKind
	ProviderConfigUsageListGroupVersionKind schema.GroupVersionKind
}

// Setup adds controllers that reconcile the provider's ProviderConfigs
// (namespaced and cluster-scoped) by accounting for their current usage.
//
// Every MR in a homeplane provider is namespaced, so every usage record
// is a namespaced ProviderConfigUsage — there is no cluster-scoped usage
// type, even for a ClusterProviderConfig. Instead the usage lives beside
// the namespaced MR that created it and records which kind of config it
// refers to.
func Setup(mgr ctrl.Manager, o controller.Options, k Kinds) error {
	if err := setup(mgr, o, k, false); err != nil {
		return err
	}
	return setup(mgr, o, k, true)
}

func setup(mgr ctrl.Manager, o controller.Options, k Kinds, cluster bool) error {
	groupKind, configKind := k.ProviderConfigGroupKind, k.ProviderConfigKind
	configGVK, forObject := k.ProviderConfigGroupVersionKind, k.ProviderConfig
	if cluster {
		groupKind, configKind = k.ClusterProviderConfigGroupKind, k.ClusterProviderConfigKind
		configGVK, forObject = k.ClusterProviderConfigGroupVersionKind, k.ClusterProviderConfig
	}
	name := providerconfig.ControllerName(groupKind)

	of := resource.ProviderConfigKinds{
		Config:    configGVK,
		Usage:     k.ProviderConfigUsageGroupVersionKind,
		UsageList: k.ProviderConfigUsageListGroupVersionKind,
	}

	r := providerconfig.NewReconciler(mgr, of,
		providerconfig.WithLogger(o.Logger.WithValues("controller", name)),
		providerconfig.WithRecorder(event.NewAPIRecorder(mgr.GetEventRecorderFor(name)))) //nolint:staticcheck // TODO(jbw976) Crossplane needs to update to the new events API, see https://github.com/crossplane/crossplane/issues/7152

	return ctrl.NewControllerManagedBy(mgr).
		Named(name).
		WithOptions(o.ForControllerRuntime()).
		For(forObject).
		Watches(k.ProviderConfigUsage, &resource.EnqueueRequestForProviderConfig{Kind: configKind}).
		Complete(ratelimiter.NewReconciler(name, r, o.GlobalRateLimiter))
}
