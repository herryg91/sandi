//go:build !ios

package vault_repository_test

func (s *faultyStore) WriteInitial(loc string, data []byte, homeChild string) error {
	if err := s.step("new", loc); err != nil {
		return err
	}
	return s.Desktop.WriteInitial(loc, data, homeChild)
}
