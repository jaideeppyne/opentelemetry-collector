// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package pprofile // import "go.opentelemetry.io/collector/pdata/pprofile"

// MergeTo merges the current Profiles into dest, updating the destination
// dictionary as needed and appending the resource profiles.
// The source Profiles is consumed and marked read-only after this operation.
func (ms Profiles) MergeTo(dest Profiles) error {
	ms.getState().AssertMutable()
	dest.getState().AssertMutable()
	if ms.getOrig() == dest.getOrig() {
		return nil
	}

	// Reserve index 0 of every destination table for its zero value before
	// remapping. switchDictionary only remaps indices > 0 (index 0 is the
	// reserved slot that every unset reference resolves to), so if the
	// destination dictionary starts out empty the first entry merged in would
	// otherwise land at index 0 and make unset references resolve to real data.
	reserveDictionaryZeroValues(dest.Dictionary())

	if err := ms.switchDictionary(ms.Dictionary(), dest.Dictionary()); err != nil {
		return err
	}

	ms.ResourceProfiles().MoveAndAppendTo(dest.ResourceProfiles())
	ms.MarkReadOnly()

	return nil
}
