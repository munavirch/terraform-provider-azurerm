// Copyright IBM Corp. 2014, 2026
// SPDX-License-Identifier: MPL-2.0

package helpers_test

import (
	"reflect"
	"sort"
	"testing"

	"github.com/hashicorp/go-azure-helpers/lang/pointer"
	"github.com/hashicorp/go-azure-sdk/resource-manager/web/2023-12-01/webapps"
	"github.com/hashicorp/terraform-provider-azurerm/internal/services/appservice/helpers"
)

func TestExpandFlexConsumptionStorageAppSettings(t *testing.T) {
	const connectionString = "DefaultEndpointsProtocol=https;AccountName=example;AccountKey=key;EndpointSuffix=core.windows.net"

	cases := []struct {
		name                      string
		storageUsesMSI            bool
		storageStringFlex         string
		storageConnStringForFCApp string
		expected                  []webapps.NameValuePair
	}{
		{
			name:              "identity-based auth writes no legacy AzureWebJobsStorage",
			storageUsesMSI:    true,
			storageStringFlex: connectionString,
		},
		{
			name:                      "connection string auth writes the legacy app settings",
			storageUsesMSI:            false,
			storageStringFlex:         connectionString,
			storageConnStringForFCApp: "DEPLOYMENT_STORAGE_CONNECTION_STRING",
			expected: []webapps.NameValuePair{
				{
					Name:  pointer.To("AzureWebJobsStorage"),
					Value: pointer.To(connectionString),
				},
				{
					Name:  pointer.To("DEPLOYMENT_STORAGE_CONNECTION_STRING"),
					Value: pointer.To(connectionString),
				},
			},
		},
		{
			name:           "no connection string writes nothing",
			storageUsesMSI: false,
		},
	}

	for _, v := range cases {
		t.Run(v.name, func(t *testing.T) {
			actual := helpers.ExpandFlexConsumptionStorageAppSettings(nil, v.storageUsesMSI, v.storageStringFlex, v.storageConnStringForFCApp)
			if len(actual) != len(v.expected) {
				t.Fatalf("expected %d app settings, got %d: %+v", len(v.expected), len(actual), actual)
			}
			sort.Slice(actual, func(i, j int) bool {
				return *actual[i].Name < *actual[j].Name
			})
			if !reflect.DeepEqual(actual, v.expected) {
				t.Fatalf("expected %+v, got %+v", v.expected, actual)
			}
		})
	}
}

func TestMergeUserAppSettings(t *testing.T) {
	cases := []struct {
		service  []webapps.NameValuePair
		user     map[string]string
		expected []webapps.NameValuePair // Note: The function doesn't preserve the order of the list
	}{
		{
			service: []webapps.NameValuePair{
				{
					Name:  pointer.To("test"),
					Value: pointer.To("ServiceValue"),
				},
			},
			user: map[string]string{
				"test": "UserValue",
			},
			expected: []webapps.NameValuePair{
				{
					Name:  pointer.To("test"),
					Value: pointer.To("UserValue"),
				},
			},
		},
		{
			service: []webapps.NameValuePair{
				{
					Name:  pointer.To("test"),
					Value: pointer.To("ServiceValue"),
				},
				{
					Name:  pointer.To("test2"),
					Value: pointer.To("ServiceValue2"),
				},
				{
					Name:  pointer.To("test3"),
					Value: pointer.To("ServiceValue3"),
				},
				{
					Name:  pointer.To("test4"),
					Value: pointer.To("ServiceValue4"),
				},
			},
			user: map[string]string{
				"test":  "UserValue",
				"test4": "UserValue4",
			},
			expected: []webapps.NameValuePair{
				{
					Name:  pointer.To("test"),
					Value: pointer.To("UserValue"),
				},
				{
					Name:  pointer.To("test2"),
					Value: pointer.To("ServiceValue2"),
				},
				{
					Name:  pointer.To("test3"),
					Value: pointer.To("ServiceValue3"),
				},
				{
					Name:  pointer.To("test4"),
					Value: pointer.To("UserValue4"),
				},
			},
		},
	}

	for _, v := range cases {
		actualRaw := helpers.MergeUserAppSettings(&v.service, v.user)
		actual := *actualRaw
		sort.Slice(actual, func(i, j int) bool {
			return *actual[i].Name < *actual[j].Name
		})
		if !reflect.DeepEqual(actual, v.expected) {
			t.Fatalf("expected %+v, got %+v", v.expected, actual)
		}
	}
}
