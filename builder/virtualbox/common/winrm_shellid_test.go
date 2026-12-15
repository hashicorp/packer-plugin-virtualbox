// Copyright IBM Corp. 2013, 2025
// SPDX-License-Identifier: MPL-2.0

package common

import (
	"testing"

	"github.com/masterzen/winrm"
)

// Regression test for the bug this fixes (see go.mod bump in this same
// change): github.com/masterzen/winrm's ParseOpenShellResponse silently
// returned an empty ShellId for a perfectly valid CreateShellResponse
// envelope. CreateShell() itself "succeeds" (it doesn't need a shell ID),
// but every later WinRM operation (Command, Receive, Signal, Delete) is
// then sent with an empty Selector Name="ShellId" and rejected by the
// Windows WinRM service with "InvalidSelectors ... requires ShellId" --
// breaking every virtualbox-iso build that uses the winrm communicator.
//
// The envelope below was captured off the wire from a real Windows guest's
// CreateShellResponse during a virtualbox-iso build; it is a valid,
// unmodified response, not a contrived minimal case. This test fails
// against the masterzen/winrm commit this plugin pinned before this change
// (5f8e6c707321) and passes against the bumped dependency.
func TestWinRMParseOpenShellResponse_ExtractsShellId(t *testing.T) {
	const envelope = `<s:Envelope xml:lang="en-US" xmlns:s="http://www.w3.org/2003/05/soap-envelope" xmlns:a="http://schemas.xmlsoap.org/ws/2004/08/addressing" xmlns:x="http://schemas.xmlsoap.org/ws/2004/09/transfer" xmlns:w="http://schemas.dmtf.org/wbem/wsman/1/wsman.xsd" xmlns:rsp="http://schemas.microsoft.com/wbem/wsman/1/windows/shell" xmlns:p="http://schemas.microsoft.com/wbem/wsman/1/wsman.xsd"><s:Header><a:Action>http://schemas.xmlsoap.org/ws/2004/09/transfer/CreateResponse</a:Action><a:MessageID>uuid:518E7D11-A913-4790-83F2-A2C7ADDE87CC</a:MessageID><a:To>http://schemas.xmlsoap.org/ws/2004/08/addressing/role/anonymous</a:To><a:RelatesTo>uuid:48fb15de-dcda-4dbb-9cf5-62fbda815ba0</a:RelatesTo></s:Header><s:Body><x:ResourceCreated><a:Address>http://127.0.0.1:2355/wsman</a:Address><a:ReferenceParameters><w:ResourceURI>http://schemas.microsoft.com/wbem/wsman/1/windows/shell/cmd</w:ResourceURI><w:SelectorSet><w:Selector Name="ShellId">8AA69C9A-E6E6-4261-B0C3-6E35FADE0BDE</w:Selector></w:SelectorSet></a:ReferenceParameters></x:ResourceCreated></s:Body></s:Envelope>`
	const wantShellID = "8AA69C9A-E6E6-4261-B0C3-6E35FADE0BDE"

	id, err := winrm.ParseOpenShellResponse(envelope)
	if err != nil {
		t.Fatalf("ParseOpenShellResponse returned an error: %v", err)
	}
	if id != wantShellID {
		t.Fatalf("ParseOpenShellResponse returned ShellId %q, want %q (envelope is a valid, unmodified CreateShellResponse)", id, wantShellID)
	}
}
