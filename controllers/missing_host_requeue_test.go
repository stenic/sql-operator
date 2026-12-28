/*
Copyright 2021 Stenic BV.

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

package controllers

import (
	"context"
	"testing"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/record"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	steniciov1alpha1 "github.com/stenic/sql-operator/api/v1alpha1"
)

func TestReconcileMissingSqlHostRequeues(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := steniciov1alpha1.AddToScheme(scheme); err != nil {
		t.Fatalf("failed to add scheme: %v", err)
	}

	refreshRate := 10 * time.Second

	t.Run("SqlUser requeues when SqlHost is missing", func(t *testing.T) {
		user := &steniciov1alpha1.SqlUser{
			ObjectMeta: metav1.ObjectMeta{Name: "u1", Namespace: "default"},
			Spec: steniciov1alpha1.SqlUserSpec{
				HostRef: steniciov1alpha1.SqlObjectRef{Name: "missing-host"},
			},
		}
		c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(user).Build()
		r := &SqlUserReconciler{
			Client:      c,
			Scheme:      scheme,
			Recorder:    record.NewFakeRecorder(10),
			RefreshRate: refreshRate,
		}

		res, err := r.Reconcile(context.Background(), ctrl.Request{
			NamespacedName: types.NamespacedName{Name: "u1", Namespace: "default"},
		})
		if err != nil {
			t.Fatalf("expected nil error for missing SqlHost, got %v", err)
		}
		if res.RequeueAfter != refreshRate {
			t.Fatalf("expected RequeueAfter=%v, got %v", refreshRate, res.RequeueAfter)
		}
	})

	t.Run("SqlDatabase requeues when SqlHost is missing", func(t *testing.T) {
		db := &steniciov1alpha1.SqlDatabase{
			ObjectMeta: metav1.ObjectMeta{Name: "db1", Namespace: "default"},
			Spec: steniciov1alpha1.SqlDatabaseSpec{
				HostRef: steniciov1alpha1.SqlObjectRef{Name: "missing-host"},
			},
		}
		c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(db).Build()
		r := &SqlDatabaseReconciler{
			Client:      c,
			Scheme:      scheme,
			Recorder:    record.NewFakeRecorder(10),
			RefreshRate: refreshRate,
		}

		res, err := r.Reconcile(context.Background(), ctrl.Request{
			NamespacedName: types.NamespacedName{Name: "db1", Namespace: "default"},
		})
		if err != nil {
			t.Fatalf("expected nil error for missing SqlHost, got %v", err)
		}
		if res.RequeueAfter != refreshRate {
			t.Fatalf("expected RequeueAfter=%v, got %v", refreshRate, res.RequeueAfter)
		}
	})
}
