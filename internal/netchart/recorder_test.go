package netchart

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/goxray/desktop/internal/netchart/mocks"
)

func TestRecorder_NilSource(t *testing.T) {
	rec := NewRecorder(nil)

	require.Equal(t, 0, rec.WrittenSinceLast())
	require.Equal(t, 0, rec.ReadSinceLast())
}

func TestRecorder(t *testing.T) {
	incR, incW := 0, 0
	i := 0
	sourceMock := mocks.NewMockSource(gomock.NewController(t))
	sourceMock.EXPECT().BytesRead().DoAndReturn(func() int {
		i++
		incR += 1 * i * bytesToMb
		return incR
	}).AnyTimes()
	sourceMock.EXPECT().BytesWritten().DoAndReturn(func() int {
		i++
		incW += 1 * i * bytesToMb
		return incW
	}).AnyTimes()

	rec := NewRecorder(sourceMock)
	rec.recordLimit = 10
	rec.interval = time.Millisecond

	require.Equal(t, rec.interval, rec.RecordInterval())

	rec.Start()
	require.Eventually(t, func() bool {
		return len(rec.Read()) > rec.recordLimit && len(rec.Written()) > rec.recordLimit
	}, time.Millisecond*100, time.Millisecond)
	rec.Stop()

	read := rec.Read()
	written := rec.Written()

	require.Len(t, read, rec.recordLimit+1)
	require.Len(t, written, rec.recordLimit+1)
	requireConsecutiveStep(t, read, 4)
	requireConsecutiveStep(t, written, 4)
	require.Positive(t, rec.BytesWritten())
	require.Positive(t, rec.BytesRead())
}

func requireConsecutiveStep(t *testing.T, values []float64, step float64) {
	t.Helper()
	for i := 1; i < len(values); i++ {
		require.Equal(t, step, values[i]-values[i-1])
	}
}
