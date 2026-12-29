const FORMATTING_TAG = /<\/?(p|br|div|span|ol|ul|li|strong|b|em|i|u|h[1-6]|a)(\s[^>]*)?\/?>/i;

/** Rich text from the CRM as plain text, keeping its lines and bullets. */
export function plainText(text: string): string {
  if (!FORMATTING_TAG.test(text)) return text;
  const lines = text.replace(/<li(\s[^>]*)?>/gi, '\n• ').replace(/<br\s*\/?>|<\/(p|div|li|h[1-6])>/gi, '\n');
  // parsing never runs scripts or loads anything, and only the text is used
  return (new DOMParser().parseFromString(lines, 'text/html').body.textContent ?? '')
    .replace(/•\s+/g, '• ')
    .replace(/\s*\n\s*/g, '\n')
    .trim();
}
