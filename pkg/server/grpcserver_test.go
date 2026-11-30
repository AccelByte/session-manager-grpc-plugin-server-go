// Copyright (c) 2026 AccelByte Inc. All Rights Reserved.
// This is licensed software from AccelByte Inc, for limitations
// and restrictions contact your company contract manager.

package server

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"

	"accelbyte.net/session-manager-grpc-plugin-server-go/pkg/observability"
	sessionmanager "accelbyte.net/session-manager-grpc-plugin-server-go/pkg/pb"
)

func TestOnSessionCreated_LogsIdentityNotPayload(t *testing.T) {
	var buf bytes.Buffer
	ctx := observability.ContextWithLogger(context.Background(), slog.New(slog.NewJSONHandler(&buf, nil)))

	request := &sessionmanager.SessionCreatedRequest{
		Session: &sessionmanager.GameSession{
			Secret: "do-not-log-this-secret",
			Session: &sessionmanager.BaseSession{
				Id:        "session-1",
				Namespace: "mygame",
				Members:   []*sessionmanager.User{{Id: "user-1"}, {Id: "user-2"}},
			},
		},
	}

	response, err := (&SessionManager{}).OnSessionCreated(ctx, request)
	if err != nil {
		t.Fatalf("OnSessionCreated returned error: %v", err)
	}
	if got := response.GetSession().GetSession().GetAttributes().GetFields()["SAMPLE"].GetStringValue(); got != "value from GRPC server" {
		t.Errorf("SAMPLE attribute = %q, want %q", got, "value from GRPC server")
	}

	out := buf.String()
	for _, leaked := range []string{"do-not-log-this-secret", "user-1", "user-2"} {
		if strings.Contains(out, leaked) {
			t.Errorf("log output contains %q: %s", leaked, out)
		}
	}

	var line map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &line); err != nil {
		t.Fatalf("want exactly one JSON log line, got %q: %v", out, err)
	}
	if line[observability.AttrAGSSessionID] != "session-1" {
		t.Errorf("%s = %v, want session-1", observability.AttrAGSSessionID, line[observability.AttrAGSSessionID])
	}
	if line[observability.AttrAGSNamespace] != "mygame" {
		t.Errorf("%s = %v, want mygame", observability.AttrAGSNamespace, line[observability.AttrAGSNamespace])
	}
	if line[observability.AttrSessionMemberCount] != float64(2) {
		t.Errorf("%s = %v, want 2", observability.AttrSessionMemberCount, line[observability.AttrSessionMemberCount])
	}
}
