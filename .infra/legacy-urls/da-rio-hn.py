"""Print a Cloudflare Bulk Redirect List for the retired site; no API writes."""
import csv
import sys

# Published articles, Lýd chapters and Mergo before the domain change (6eb51db).
# This is a fixed historical inventory, not the current site's route table.
DIRECTORIES = (
    "/en/posts/deciwave/",
    "/en/posts/delete-facebook-1/",
    "/en/posts/delete-facebook-2/",
    "/en/posts/delete-facebook/",
    "/en/posts/geekvana/",
    "/en/posts/introduction-liquid-organizations/",
    "/en/posts/portal-between-ruby-and-go/",
    "/es/posts/blockchain-si-o-no/",
    "/es/posts/delete-facebook-1/",
    "/es/posts/delete-facebook-2/",
    "/es/posts/delete-facebook/",
    "/es/posts/diez-cosas-no-deberias-hacer-en-facebook/",
    "/es/posts/introduccion-organizaciones-liquidas/",
    "/es/posts/manifiesto-acampada-sol/",
    "/es/posts/manifiesto-red-neutral/",
    "/es/posts/pequena-reflexion/",
    "/es/posts/porque-deberias-temer-facebook/",
    "/es/posts/tejiendo-el-cambio/",
    "/posts/delete-facebook-1/",
    "/posts/delete-facebook-2/",
    "/posts/delete-facebook/",
    "/posts/manifest-assemblees-constituents-contrapoder/",
    "/posts/perque-temer-facebook/",
    "/rizoma/001/",
    "/rizoma/002/",
    "/rizoma/003/",
    "/rizoma/004/",
    "/lyd/",
    "/lyd/nexus/",
    "/lyd/flow/",
    "/lyd/delegation/",
    "/mergo/",
)


def routes():
    yield "/", "/"
    yield "/index.html", "/"
    # The historical source was contact.md, not a directory.
    yield "/contact", "/contact/"
    yield "/contact.html", "/contact/"
    yield "/contact/", "/contact/"
    for path in DIRECTORIES:
        yield path.rstrip("/"), path
        yield path, path
        yield path + "index.html", path


def write_csv(output):
    writer = csv.writer(output, lineterminator="\n")
    for source, target in routes():
        # Both schemes; preserve query, not subdomains, subpaths or suffixes.
        writer.writerow(("da.rio.hn" + source, "https://dario.cat" + target,
                         308, "TRUE", "FALSE", "FALSE", "FALSE"))


if __name__ == "__main__":
    write_csv(sys.stdout)
