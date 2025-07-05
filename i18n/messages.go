package i18n

var messages = map[string]map[string]string{
	"en": {
		KeyAuthInvalidCredentials:   "Invalid credentials",
		KeyAuthEmailTaken:           "Email is already registered",
		KeyAuthInvalidRefresh:       "Invalid refresh token",
		KeyCommonInvalidRequestBody: "Invalid request body",
		KeyValidationFailed:         "Validation failed",

		KeyUserNotFound: "User not found",
	},
	"ru": {
		KeyAuthInvalidCredentials:   "Неверные учетные данные",
		KeyAuthEmailTaken:           "Пользователь с таким email уже существует",
		KeyAuthInvalidRefresh:       "Недействительный refresh токен",
		KeyCommonInvalidRequestBody: "Неверное тело запроса",
		KeyValidationFailed:         "Ошибка валидации",

		KeyUserNotFound: "Пользователь не найден",
	},
}

// Get returns the localized message for lang and key, or the key if missing.
func Get(lang, key string) string {
	if tbl, ok := messages[lang]; ok {
		if txt, ok := tbl[key]; ok {
			return txt
		}
	}
	// fallback to english
	if tblEn, okEn := messages["en"]; okEn {
		if txtEn, ok2 := tblEn[key]; ok2 {
			return txtEn
		}
	}
	return key
}
