package unitconv

func Convert(value float64, from string, to string) (float64, error) {
	sourceUnit, exists := Units[from]
	if !exists {
		return 0, ErrUnknownUnit
	}

	destinationUnit, exists := Units[to]
	if !exists {
		return 0, ErrUnknownUnit
	}

	if sourceUnit.Category != destinationUnit.Category {
		return 0, ErrIncompatibleUnits
	}

	baseValue := value * sourceUnit.Factor

	result := baseValue / destinationUnit.Factor

	return result, nil

}
