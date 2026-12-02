package dictionary

const (
	// ErrNotFound means the word isn't in the dictionary.
	ErrNotFound = DictionaryErr("could not find the word you were looking for")
	// ErrWordExists means Add was given a word that is already there.
	ErrWordExists = DictionaryErr("cannot add word because it already exists")
	// ErrWordDoesNotExist means Update or Delete was given a missing word.
	ErrWordDoesNotExist = DictionaryErr("cannot perform operation on word because it does not exist")
)

// DictionaryErr is an error that can be a constant.
type DictionaryErr string

func (e DictionaryErr) Error() string {
	return string(e)
}

// Dictionary maps words to their definitions.
type Dictionary map[string]string

// Search returns the definition of word.
func (d Dictionary) Search(word string) (string, error) {
	definition, ok := d[word]
	if !ok {
		return "", ErrNotFound
	}
	return definition, nil
}

// Add stores a new word.
func (d Dictionary) Add(word, definition string) error {
	_, err := d.Search(word)
	switch err {
	case ErrNotFound:
		d[word] = definition
	case nil:
		return ErrWordExists
	default:
		return err
	}
	return nil
}

// Update changes the definition of an existing word.
func (d Dictionary) Update(word, definition string) error {
	_, err := d.Search(word)
	switch err {
	case ErrNotFound:
		return ErrWordDoesNotExist
	case nil:
		d[word] = definition
	default:
		return err
	}
	return nil
}

// Delete removes an existing word.
func (d Dictionary) Delete(word string) error {
	_, err := d.Search(word)
	switch err {
	case ErrNotFound:
		return ErrWordDoesNotExist
	case nil:
		delete(d, word)
	default:
		return err
	}
	return nil
}
