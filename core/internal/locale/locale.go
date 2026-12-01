package locale

const (
	English = "en"
	Thai    = "th"
)

func Supported(language string) bool { return language == English || language == Thai }

func Text(language, english, thai string) string {
	if language == Thai {
		return thai
	}
	return english
}
