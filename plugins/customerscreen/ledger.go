package customerscreen

import "karots-suite/internal/ledgercheck"

// The customer screen's own rules the data can show (docs/rules/plugins/customerscreen.md).
func init() {
	// CSC-1: a live pairing code names one screen; a linked screen names the till device it follows.
	ledgercheck.Add("CSC-1", `
		SELECT 'screen ' || s.id, 'code ' || s.code || ' is live on another screen too'
		FROM cs_screens s
		WHERE s.code_until > now()
		  AND EXISTS (SELECT 1 FROM cs_screens o WHERE o.id <> s.id AND o.code = s.code AND o.code_until > now())
		UNION ALL
		SELECT 'screen ' || s.id, 'linked with no till device'
		FROM cs_screens s
		WHERE s.linked_at IS NOT NULL AND COALESCE(s.device, '') = ''`)
	// CSC-8: slideshow files sit in the plugin's folder, within their limits (a video 50 MB, 500 MB in all).
	ledgercheck.Add("CSC-8", `
		SELECT 'media ' || m.id, format('%s %s, %s bytes', m.kind, m.url, m.size)
		FROM cs_media m
		WHERE m.url NOT LIKE '/uploads/customerscreen/%'
		   OR (m.kind = 'video' AND m.size > 50 * 1024 * 1024)
		UNION ALL
		SELECT 'slideshow', format('%s bytes in all', sum(size))
		FROM cs_media HAVING sum(size) > 500 * 1024 * 1024`)
}
