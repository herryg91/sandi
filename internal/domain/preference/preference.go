package preference

func (p *preference) LastVault() (string, bool) {
	loc, ok := p.repo.Get(KeyLastVault)
	return loc, ok && loc != ""
}

func (p *preference) SetLastVault(loc string) error {
	return p.repo.Set(KeyLastVault, loc)
}
