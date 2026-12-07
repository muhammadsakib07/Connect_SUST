export const MAX_POST_CONTENT_LENGTH = 10000;
// HTML maxlength counts UTF-16 code units; inputs are capped by code point below.
export const MAX_POST_CONTENT_CODE_UNITS = MAX_POST_CONTENT_LENGTH * 2;

export function limitPostContent(value) {
    return Array.from(value)
        .slice(0, MAX_POST_CONTENT_LENGTH)
        .join("");
}

export function countPostContentCharacters(value) {
    return Array.from(value).length;
}
