<!--
publish: false
-->

# Restoring links to da.rio.hn (T33 / ART-020)

The owner retired this hostname and wants the historical reading links to
work without restoring its origin. The last site tree before the domain change
was `6eb51db`. Its 27 published articles (including four Rizoma issues),
four Lýd chapters, Mergo endpoint, homepage and Contact page have current equivalents.
This is a fixed inventory, not a rule that sends arbitrary requests to the
new site. Do not derive additional URLs from intermediate Git filenames.

## Prepare and review

Run from the repository root with Python 3.9 or later:

```sh
python3 .infra/legacy-urls/test_redirects.py
python3 .infra/legacy-urls/da-rio-hn.py > /tmp/da.rio.hn.csv
```

The [headerless CSV](https://developers.cloudflare.com/rules/url-forwarding/bulk-redirects/reference/csv-file-format/)
has 101 unique sources. An omitted scheme matches both HTTP and HTTPS.
Bare, slash and index.html paths for the 32 directories go directly to their
HTTPS directory URLs. The root and Contact have separate aliases. Preserve
the query string, but never include subdomains, match subpaths, append a
suffix or take a destination from user input. Leave fragments out of the
target so browsers can inherit them. The old HTTP-to-HTTPS policy may add a hop.

Neither generating the file nor deploying dario.cat activates this list.
The old hostname must already be proxied and covered by TLS. Do not change
DNS, WebFinger, mail or the separate rizoma.da.rio.hn hostname. Drafts,
unspecified files and unknown paths are not redirected by this list.

For ART-021 the owner confirmed that the historical Go import path was never
used. Redirect all three Mergo aliases to `https://dario.cat/mergo/`, including
requests with `?go-get=1`. The current import path is `dario.cat/mergo`; the
redirect does not provide compatibility for the retired Go prefix.

## Activate only after approval

1. Check the rio.hn account's existing rules, order, list names and quota.
   Stop on conflicts. Use a new dedicated [Bulk Redirect List](https://developers.cloudflare.com/rules/url-forwarding/bulk-redirects/create-dashboard/)
   named `da_rio_hn_reading`, not an existing list. Import and review the CSV.
2. Create a dedicated rule using that list. Select the expression editor,
   keep the rule key `http.request.full_uri`, and use this filter:

   ```text
   http.host eq "da.rio.hn" and http.request.method in {"GET" "HEAD"} and http.request.full_uri in $da_rio_hn_reading
   ```

3. Save as a draft until authorized. Check both source and destination hosts
   before enabling. Never replace the account ruleset or add a wildcard fallback.
4. After activation verify GET and HEAD status and Location for every source
   over HTTPS, then check HTTP, repeated and encoded query values and a browser
   fragment. For example:

   ```sh
   curl -sSI 'https://da.rio.hn/es/posts/tejiendo-el-cambio?x=a%2Bb&x=c'
   curl -sSI 'https://da.rio.hn/en/posts/portal-between-ruby-and-go/index.html'
   ```

   Expect 308 to the exact mapped URL with the original query and a final 200.
   Confirm an unlisted test path does not redirect to dario.cat. Document
   activation separately from the checked-in mapping.

Rollback: disable only this rule, verify previous behavior, then remove its list
only if no other rule references it. A cached permanent redirect may outlast
rollback.
