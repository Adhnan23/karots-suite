package ledgercheck

// Product families (docs/rules/variants.md): a variant copies its family (VAR-4/5),
// is named by it (VAR-3), and has exactly one fitting value per level (VAR-1/2).
func init() {
	checks = append(checks,
		// VAR-1: one value per level of its family, and one variant per combination.
		check{"VAR-1", `
			SELECT 'product ' || p.id, format('%s values for %s levels', COUNT(v.level_id), (SELECT COUNT(*) FROM family_levels l WHERE l.family_id = p.family_id))
			FROM products p LEFT JOIN product_variant_values v ON v.product_id = p.id
			  LEFT JOIN family_levels l ON l.id = v.level_id AND l.family_id = p.family_id
			WHERE p.family_id IS NOT NULL AND p.merged_into_id IS NULL
			GROUP BY p.id
			HAVING COUNT(l.id) <> (SELECT COUNT(*) FROM family_levels l WHERE l.family_id = p.family_id)
			    OR COUNT(v.level_id) <> COUNT(l.id)
			UNION ALL
			SELECT 'family ' || p.family_id, format('products %s share one combination', string_agg(p.id::text, ', '))
			FROM products p
			JOIN LATERAL (SELECT string_agg(v.value_id::text, ',' ORDER BY v.level_id) AS combo
			              FROM product_variant_values v WHERE v.product_id = p.id) c ON true
			WHERE p.family_id IS NOT NULL AND p.merged_into_id IS NULL
			GROUP BY p.family_id, c.combo HAVING COUNT(*) > 1`},

		// VAR-2: a value fits where it sits: it belongs to that level, and an own value
		// hangs under the variant's value one level up; a shared value is used only
		// where that parent has no own values at this level.
		check{"VAR-2", `
			SELECT 'product ' || p.id, format('value %s at level %s', fv.value, l.name)
			FROM products p
			JOIN product_variant_values v ON v.product_id = p.id
			JOIN family_levels l ON l.id = v.level_id
			JOIN family_values fv ON fv.id = v.value_id
			LEFT JOIN family_levels up ON up.family_id = l.family_id AND up.position = l.position - 1
			LEFT JOIN product_variant_values pv ON pv.product_id = p.id AND pv.level_id = up.id
			WHERE p.family_id IS NOT NULL AND p.merged_into_id IS NULL AND (
			      fv.level_id <> l.id
			   OR (fv.parent_value_id IS NOT NULL AND fv.parent_value_id IS DISTINCT FROM pv.value_id)
			   OR (fv.parent_value_id IS NULL AND pv.value_id IS NOT NULL AND EXISTS (
			          SELECT 1 FROM family_values o WHERE o.level_id = l.id AND o.parent_value_id = pv.value_id)))`},

		// VAR-3: a variant's name is its family's name and its values in level order.
		check{"VAR-3", `
			SELECT 'product ' || p.id, format('named %L, should be %L', p.name, f.name || ' ' || n.vals)
			FROM products p JOIN product_families f ON f.id = p.family_id
			JOIN LATERAL (SELECT string_agg(fv.value, ' ' ORDER BY l.position) AS vals
			              FROM product_variant_values v JOIN family_levels l ON l.id = v.level_id
			              JOIN family_values fv ON fv.id = v.value_id WHERE v.product_id = p.id) n ON true
			WHERE p.merged_into_id IS NULL AND p.name IS DISTINCT FROM f.name || ' ' || n.vals`},

		// VAR-4: the shared fields are the family's.
		check{"VAR-4", `
			SELECT 'product ' || p.id, 'differs from family ' || f.id
			FROM products p JOIN product_families f ON f.id = p.family_id
			WHERE p.merged_into_id IS NULL AND (
			      p.category_id <> f.category_id OR p.unit_id <> f.unit_id OR p.tax_rate <> f.tax_rate
			   OR p.preferred_supplier_id IS DISTINCT FROM f.preferred_supplier_id
			   OR p.has_expiry <> f.has_expiry OR p.track_serial <> f.track_serial
			   OR p.warranty_months <> f.warranty_months
			   OR (NOT p.own_picture AND p.picture_url <> f.picture_url))`},

		// VAR-5: a variant not on its own price has its last priced value's price, else
		// the family's; wholesale the family's.
		check{"VAR-5", `
			SELECT 'product ' || p.id, format('price %s / %s, should be %s / %s', p.selling_price, p.wholesale_price, COALESCE(vp.price, f.selling_price), COALESCE(vw.price, f.wholesale_price))
			FROM products p JOIN product_families f ON f.id = p.family_id
			LEFT JOIN LATERAL (SELECT fv.selling_price AS price FROM product_variant_values v
			    JOIN family_levels l ON l.id = v.level_id JOIN family_values fv ON fv.id = v.value_id
			    WHERE v.product_id = p.id AND fv.selling_price IS NOT NULL ORDER BY l.position DESC LIMIT 1) vp ON true
			LEFT JOIN LATERAL (SELECT fv.wholesale_price AS price FROM product_variant_values v
			    JOIN family_levels l ON l.id = v.level_id JOIN family_values fv ON fv.id = v.value_id
			    WHERE v.product_id = p.id AND fv.wholesale_price IS NOT NULL ORDER BY l.position DESC LIMIT 1) vw ON true
			WHERE p.merged_into_id IS NULL AND NOT p.own_price
			  AND (p.selling_price <> COALESCE(vp.price, f.selling_price) OR p.wholesale_price <> COALESCE(vw.price, f.wholesale_price))`},

		// VAR-9: a family's barcode belongs to nothing else.
		check{"VAR-9", `
			SELECT 'family ' || f.id, 'barcode ' || f.barcode || ' also on product ' || COALESCE(p.id, b.product_id)
			FROM product_families f
			LEFT JOIN products p ON p.barcode = f.barcode
			LEFT JOIN product_barcodes b ON b.barcode = f.barcode
			WHERE f.barcode IS NOT NULL AND (p.id IS NOT NULL OR b.id IS NOT NULL)`},
	)
}
