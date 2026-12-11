"""Generate language specific loaders for a particular SALAD schema."""

import sys
from collections.abc import MutableMapping, MutableSequence
from io import TextIOWrapper
from typing import Any, Final, TextIO
from urllib.parse import urlsplit

from . import schema
from .codegen_base import CodeGenBase
from .cpp_codegen import CppCodeGen
from .dlang_codegen import DlangCodeGen
from .dotnet_codegen import DotNetCodeGen
from .exceptions import SchemaSaladException
from .go_codegen import GoCodeGen
from .java_codegen import JavaCodeGen
from .python_codegen import PythonCodeGen
from .ref_resolver import Loader
from .schema import shortname
from .typescript_codegen import TypeScriptCodeGen
from .utils import aslist

FIELD_SORT_ORDER: Final = ["class", "id", "name"]


def codegen(
    lang: str,
    i: list[dict[str, str]],
    schema_metadata: dict[str, Any],
    loader: Loader,
    target: str | None = None,
    examples: str | None = None,
    package: str | None = None,
    copyright: str | None = None,
    parents_map: dict[str, str] | None = None,
    spdx_copyright_text: list[str] | None = None,
    spdx_license_identifier: str | None = None,
    parser_info: str | None = None,
) -> None:
    """Generate classes with loaders for the given Schema Salad description."""
    j = {
        r["name"]: r
        for r in schema.extend_and_specialize(i, loader, expand_subtypes=lang != "python")
    }

    gen: CodeGenBase
    base = schema_metadata.get("$base", schema_metadata.get("id"))
    # ``urlsplit`` decides whether to return an encoded result based
    # on the object type. To ensure the code behaves the same for Py
    # 3.6+, we enforce that the input value is of type ``str``.
    if base is None:
        base = ""
    sp = urlsplit(base)
    pkg = (
        package
        if package
        else ".".join(list(reversed(sp.netloc.split("."))) + sp.path.strip("/").split("/"))
    )
    info = parser_info or pkg
    salad_version = schema_metadata.get("saladVersion", "v1.1")

    match lang:
        case "python" | "cpp" | "dlang":
            if target:
                dest: TextIOWrapper | TextIO = open(target, mode="w", encoding="utf-8")
            else:
                dest = sys.stdout
            match lang:
                case "cpp":
                    gen = CppCodeGen(
                        base,
                        dest,
                        examples,
                        pkg,
                        copyright,
                        spdx_copyright_text,
                        spdx_license_identifier,
                    )
                    gen.parse(list(j.values()))
                    return
                case "dlang":
                    gen = DlangCodeGen(
                        base,
                        dest,
                        examples,
                        pkg,
                        copyright,
                        info,
                        salad_version,
                    )
                    gen.parse(list(j.values()))
                    return
                case "python":
                    gen = PythonCodeGen(
                        dest,
                        copyright=copyright,
                        parents_map=parents_map,
                        parser_info=info,
                        salad_version=salad_version,
                    )
        case "java":
            gen = JavaCodeGen(
                base,
                target=target,
                examples=examples,
                package=pkg,
                copyright=copyright,
            )
        case "typescript":
            gen = TypeScriptCodeGen(base, target=target, package=pkg, examples=examples)
        case "dotnet":
            gen = DotNetCodeGen(base, target=target, package=pkg, examples=examples)
        case "go":
            gen = GoCodeGen(
                target=target,
                examples=examples,
                package=pkg,
                copyright=copyright,
                salad_version=salad_version,
            )
        case _:
            raise SchemaSaladException(f"Unsupported code generation language {lang!r}")

    gen.prologue()

    document_roots = []

    for name, rec in j.items():
        if rec["type"] in ("enum", "map", "record", "union"):
            jld = rec.get("jsonldPredicate")
            if isinstance(jld, MutableMapping):
                gen.type_loader(rec, jld.get("_container"), jld.get("noLinkCheck"))
            else:
                gen.type_loader(rec)
            gen.add_vocab(shortname(name), name)
        if rec["type"] == "record" and rec.get("extends"):
            for t in aslist(rec.get("extends")):
                if j[t]["type"] == "record" and j[t].get("abstract"):
                    gen.add_extend(name, t)

    for name, rec in j.items():
        if rec["type"] == "enum":
            for symbol in rec["symbols"]:
                gen.add_vocab(shortname(symbol), symbol)

        if rec["type"] == "record":
            if rec.get("documentRoot"):
                document_roots.append(name)

            field_names = []
            optional_fields = set()
            for field in rec.get("fields", []):
                field_name = shortname(field["name"])
                field_names.append(field_name)
                tp = field["type"]
                if isinstance(tp, MutableSequence) and tp[0] == "https://w3id.org/cwl/salad#null":
                    optional_fields.add(field_name)

            idfield = ""
            for field in rec.get("fields", []):
                if field.get("jsonldPredicate") == "@id":
                    idfield = field.get("name")

            gen.begin_class(
                name,
                aslist(rec.get("extends", [])),
                rec.get("doc", ""),
                rec.get("abstract", False),
                field_names,
                idfield,
                optional_fields,
            )
            gen.add_vocab(shortname(name), name)

            sorted_fields = sorted(
                rec.get("fields", []),
                key=lambda idx: (
                    FIELD_SORT_ORDER.index(idx["name"].split("/")[-1])
                    if idx["name"].split("/")[-1] in FIELD_SORT_ORDER
                    else 100
                ),
            )

            for field in sorted_fields:
                if field.get("jsonldPredicate") == "@id":
                    subscope = field.get("subscope")
                    fieldpred = field["name"]
                    optional = bool("https://w3id.org/cwl/salad#null" in field["type"])
                    uri_loader = gen.uri_loader(gen.type_loader(field["type"]), True, False, None)
                    gen.declare_id_field(
                        fieldpred,
                        uri_loader,
                        field.get("doc"),
                        optional,
                    )
                    break

            for field in sorted_fields:
                optional = bool("https://w3id.org/cwl/salad#null" in field["type"])
                jld = field.get("jsonldPredicate")
                fieldpred = field["name"]
                subscope = None

                if isinstance(jld, MutableMapping):
                    type_loader = gen.type_loader(
                        field["type"],
                        jld.get("_container"),
                        jld.get("noLinkCheck"),
                    )
                    ref_scope = jld.get("refScope")
                    subscope = jld.get("subscope")
                    if jld.get("typeDSL"):
                        type_loader = gen.typedsl_loader(type_loader, ref_scope)
                    elif jld.get("secondaryFilesDSL"):
                        type_loader = gen.secondaryfilesdsl_loader(type_loader)
                    elif jld.get("_type") == "@id":
                        type_loader = gen.uri_loader(
                            type_loader,
                            jld.get("identity", False),
                            False,
                            ref_scope,
                            jld.get("noLinkCheck"),
                        )
                    elif jld.get("_type") == "@vocab":
                        type_loader = gen.uri_loader(
                            type_loader, False, True, ref_scope, jld.get("noLinkCheck")
                        )

                    map_subject = jld.get("mapSubject")
                    if map_subject:
                        type_loader = gen.idmap_loader(
                            field["name"],
                            type_loader,
                            map_subject,
                            jld.get("mapPredicate"),
                        )

                    if "_id" in jld and jld["_id"][0] != "@":
                        fieldpred = jld["_id"]
                else:
                    type_loader = gen.type_loader(field["type"])

                if jld == "@id":
                    continue

                gen.declare_field(fieldpred, type_loader, field.get("doc"), optional, subscope)

            gen.end_class(name, field_names)

    root_type = list(document_roots)
    root_type.append({"type": "array", "items": document_roots})

    gen.epilogue(gen.type_loader(root_type))
