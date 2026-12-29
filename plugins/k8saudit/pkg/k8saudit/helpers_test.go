// SPDX-License-Identifier: Apache-2.0
/*
Copyright (C) 2026 The Falco Authors.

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

package k8saudit

import (
	"bytes"
	"io"
	"strings"
	"testing"
	"unsafe"

	"github.com/falcosecurity/plugin-sdk-go/pkg/sdk"
)

// bufferEventWriters is a batch of one event kept in Go memory, so that a test can
// read back what the instance wrote.
type bufferEventWriters struct{ buf bytes.Buffer }

func (b *bufferEventWriters) Get(int) sdk.EventWriter  { return b }
func (b *bufferEventWriters) Len() int                 { return 1 }
func (b *bufferEventWriters) ArrayPtr() unsafe.Pointer { return nil }
func (b *bufferEventWriters) Free()                    {}
func (b *bufferEventWriters) SetTimestamp(uint64)      {}
func (b *bufferEventWriters) Writer() io.Writer        { b.buf.Reset(); return &b.buf }

func auditIDOf(t *testing.T, event []byte) string {
	t.Helper()
	const key = `"auditID":"`
	e := string(event)
	i := strings.Index(e, key)
	if i < 0 {
		t.Fatalf("no auditID in event %s", e)
	}
	e = e[i+len(key):]
	return e[:strings.Index(e, `"`)]
}
