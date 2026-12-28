package syntax

import "fmt"

func (p *parser) senseLightIf() (*SenseLightIf, error) {
	op := &SenseLightIf{}
	return op, p.senseIf("SENSE LIGHT number", 4, &op.Number, op.Targets[:])
}

func (p *parser) senseSwitchIf() (*SenseSwitchIf, error) {
	op := &SenseSwitchIf{}
	return op, p.senseIf("SENSE SWITCH number", 6, &op.Number, op.Targets[:])
}

// senseIf reads the rest of an IF from the light or switch number on.
func (p *parser) senseIf(description string, maximum int, number *int, targets []Branch) error {
	var err error
	if *number, err = p.consoleNumber(description, 1, maximum); err != nil {
		return err
	}
	if !p.take(")") {
		return p.malformed(p.next, "expected ')' after "+description)
	}
	return p.ifLabels(targets)
}

// consoleNumber reads a constant. The manual does not allow a variable here.
func (p *parser) consoleNumber(description string, minimum, maximum int) (int, error) {
	start := p.next
	number, err := p.unsigned(description)
	if err != nil {
		return 0, err
	}
	if number.Value < minimum || number.Value > maximum {
		return 0, p.malformed(start, fmt.Sprintf("%s must be %d through %d", description, minimum, maximum))
	}
	return number.Value, nil
}
