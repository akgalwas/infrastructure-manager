/*
Copyright 2023.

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

package extensions

import (
	"encoding/json"

	gardener "github.com/gardener/gardener/pkg/apis/core/v1beta1"
	apimachineryRuntime "k8s.io/apimachinery/pkg/runtime"
	"k8s.io/utils/ptr"
)

const FalcoExtensionType = "shoot-falco-service"

type FalcoServiceConfig struct {
	// APIVersion is gardener extension api version
	APIVersion string `json:"apiVersion"`
	// Kind is extension type
	Kind string `json:"kind"`
	// Destinations are the sinks that consume Falco events
	Destinations []FalcoDestination `json:"destinations,omitempty"`
}

type FalcoDestination struct {
	// Name is the destination name
	Name string `json:"name"`
}

func NewFalcoConfig() *FalcoServiceConfig {
	return &FalcoServiceConfig{
		APIVersion:   "falco.extensions.gardener.cloud/v1alpha1",
		Kind:         "FalcoServiceConfig",
		Destinations: []FalcoDestination{{Name: "stdout"}},
	}
}

func NewFalcoExtension() (*gardener.Extension, error) {
	falcoConfig := NewFalcoConfig()
	jsonFalcoConfig, encodingErr := json.Marshal(falcoConfig)
	if encodingErr != nil {
		return nil, encodingErr
	}

	falcoExtension := &gardener.Extension{
		Type:           FalcoExtensionType,
		ProviderConfig: &apimachineryRuntime.RawExtension{Raw: jsonFalcoConfig},
	}

	return falcoExtension, nil
}

func DisableFalcoExtension() (*gardener.Extension, error) {
	return &gardener.Extension{
		Type:     FalcoExtensionType,
		Disabled: ptr.To(true),
	}, nil
}
