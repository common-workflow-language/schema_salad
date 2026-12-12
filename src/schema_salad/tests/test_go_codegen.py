"""Test Go code generation."""

import re
import shutil
import subprocess
from pathlib import Path

import pytest

from schema_salad.exceptions import SchemaException, SchemaSaladException
from schema_salad.go_codegen import GoCodeGen
from schema_salad.main import main

from .util import get_data

pytestmark = pytest.mark.skipif(shutil.which("go") is None, reason="Go is not installed")

EXPORTED = re.compile(r"^(func (\([^)]*\) )?|type )[A-Z]")


def test_record_gen(tmp_path: Path) -> None:
    """End to end test of Go generator using a one record schema."""
    go_codegen("tests/go_tests/record.yml", tmp_path)
    types = (tmp_path / "types.go").read_text()
    assert "//\tA record of primitive fields.\n" in types
    assert "\t// The name of the record.\n" in types
    check_go(tmp_path, "tests/go_tests/record_test.go")


def test_basket_gen(tmp_path: Path) -> None:
    """End to end test of Go generator using the basket schema."""
    go_codegen("tests/basket_schema.yml", tmp_path)
    types = (tmp_path / "types.go").read_text()
    for source in tmp_path.glob("*.go"):
        lines = source.read_text().splitlines()
        for above, line in zip(lines, lines[1:]):
            declared = EXPORTED.match(line)
            if declared:
                assert above.startswith("//"), line
    assert "\n// Package salad " in (tmp_path / "document.go").read_text()
    for name in re.findall(r"^type ([A-Z]\w*) (?:struct|interface|string)\b", types, re.M):
        assert f"// {name} represents " in types
    shutil.copy(get_data("tests/basket.yml"), tmp_path)
    check_go(tmp_path, "tests/go_tests/basket_test.go")


def test_id_gen(tmp_path: Path) -> None:
    """End to end test of Go generator using a schema with identifiers."""
    go_codegen("tests/go_tests/id.yml", tmp_path)
    check_go(tmp_path, "tests/go_tests/id_test.go")


def test_inherited_attributes_gen(tmp_path: Path) -> None:
    """End to end test of Go generator using a schema with an overridden field."""
    go_codegen("tests/inherited-attributes.yml", tmp_path)
    check_go(tmp_path, "tests/go_tests/inherited_test.go")


def test_class_field_gen(tmp_path: Path) -> None:
    """End to end test of Go generator using vocabulary terms."""
    go_codegen("tests/class_field_test.yml", tmp_path)
    check_go(tmp_path, "tests/go_tests/class_field_test.go")


def test_link_gen(tmp_path: Path) -> None:
    """End to end test of Go generator using a schema with links."""
    go_codegen("tests/go_tests/link.yml", tmp_path)
    check_go(tmp_path, "tests/go_tests/link_test.go")


def test_idmap_gen(tmp_path: Path) -> None:
    """End to end test of Go generator using a schema with mapSubject."""
    go_codegen("tests/go_tests/idmap.yml", tmp_path)
    check_go(tmp_path, "tests/go_tests/idmap_test.go")


def test_type_dsl_gen(tmp_path: Path) -> None:
    """End to end test of Go generator using a schema with typeDSL."""
    go_codegen("tests/go_tests/type_dsl.yml", tmp_path)
    check_go(tmp_path, "tests/go_tests/type_dsl_test.go")


def test_secondary_files_dsl_gen(tmp_path: Path) -> None:
    """End to end test of Go generator using a schema with secondaryFilesDSL."""
    go_codegen("tests/go_tests/secondary_files.yml", tmp_path)
    check_go(tmp_path, "tests/go_tests/secondary_files_test.go")


def test_helper_names_gen(tmp_path: Path) -> None:
    """End to end test of Go generator using records named after runtime helpers."""
    go_codegen("tests/go_tests/names.yml", tmp_path)
    check_go(tmp_path, "tests/go_tests/names_test.go")


def check_go(target: Path, go_test: str) -> None:
    """Check the formatting of the generated package and run the given Go test."""
    shutil.copy(get_data(go_test), target)
    assert not subprocess.check_output(["gofmt", "-l", str(target)])
    run_go(target, "vet", "./...")
    run_go(target, "test", "./...")


def test_copyright(tmp_path: Path) -> None:
    """End to end test of Go generator using a copyright string."""
    go_codegen("tests/go_tests/record.yml", tmp_path, "--codegen-copyright", "Someone\nElse")
    expected = "// The original schema is:\n// Someone\n// Else\n\npackage salad\n"
    assert expected in (tmp_path / "types.go").read_text()
    assert expected.replace("salad\n", "salad\n\n") in (tmp_path / "record.go").read_text()
    run_go(tmp_path, "vet", "./...")


def test_examples_gen(tmp_path: Path) -> None:
    """End to end test of Go generator using a directory of example documents."""
    examples = tmp_path / "examples"
    examples.mkdir()
    (examples / "valid_record.yml").write_text(
        "count: 1\nratio: 1\nactive: true\nscores: []\nname: a\n"
    )
    (examples / "invalid_record.yml").write_text("count: a\n")
    target = tmp_path / "package"
    go_codegen("tests/go_tests/record.yml", target, "--codegen-examples", str(examples))
    assert "invalid_record.yml" not in (target / "examples_test.go").read_text()
    assert not subprocess.check_output(["gofmt", "-l", str(target)])
    run_go(target, "test", "./...")


def test_reserved_package_name(tmp_path: Path) -> None:
    """End to end test of Go generator using a Go keyword as the package name."""
    go_codegen("tests/go_tests/record.yml", tmp_path, "--codegen-package", "example.com/go")
    assert "\npackage saladgo\n" in (tmp_path / "types.go").read_text()
    assert "\n// Package saladgo " in (tmp_path / "document.go").read_text()


def test_examples_without_valid_documents(tmp_path: Path) -> None:
    """End to end test of Go generator using a directory without valid examples."""
    examples = tmp_path / "examples"
    examples.mkdir()
    target = tmp_path / "package"
    go_codegen("tests/go_tests/record.yml", target, "--codegen-examples", str(examples))
    assert not (target / "examples_test.go").exists()


def test_type_loader_edge_cases() -> None:
    """Test that the Go code generator handles null unions and unknown types."""
    generator = GoCodeGen(None, None, "salad", None, "v1.2")
    assert generator.type_loader(["null"]).name == "parseNull"
    with pytest.raises(SchemaException, match="Unsupported type"):
        generator.type_loader({"type": "nonsense"})


def test_unknown_language(tmp_path: Path) -> None:
    """Test that an unknown codegen language is rejected."""
    argv = ["--codegen", "cobol", "--codegen-target", str(tmp_path)]
    with pytest.raises(SchemaSaladException, match="Unsupported code generation language"):
        main(argv + [get_data("tests/go_tests/record.yml")])


def go_codegen(schema: str, target: Path, *options: str) -> None:
    """Help using the Go code generation function."""
    argv = ["--codegen", "go", "--codegen-package", "example.com/salad"]
    argv += ["--codegen-target", str(target), *options]
    assert main(argv + [get_data(schema)]) == 0


def run_go(target: Path, *args: str) -> None:
    """Run the given Go command inside the generated module."""
    result = subprocess.run(["go", *args], cwd=target, capture_output=True, text=True, check=False)
    assert result.returncode == 0, result.stdout + result.stderr


def test_meta_schema_gen(tmp_path: Path) -> None:
    """End to end test of Go generator using the metaschema."""
    metaschema = Path(str(get_data("metaschema/metaschema.yml"))).parent
    go_codegen(str(metaschema / "metaschema.yml"), tmp_path)
    for source in metaschema.glob("*.*"):
        if source.suffix in (".yml", ".md"):
            shutil.copy(source, tmp_path)
    check_go(tmp_path, "tests/go_tests/metaschema_test.go")


def test_map_gen(tmp_path: Path) -> None:
    """End to end test of Go generator using a schema with map types."""
    go_codegen("tests/go_tests/map.yml", tmp_path)
    check_go(tmp_path, "tests/go_tests/map_test.go")


def test_union_gen(tmp_path: Path) -> None:
    """End to end test of Go generator using a schema with a recursive named union."""
    go_codegen("tests/go_tests/union.yml", tmp_path)
    check_go(tmp_path, "tests/go_tests/union_test.go")


def test_expression_gen(tmp_path: Path) -> None:
    """End to end test of Go generator using a schema with fields typed Expression."""
    go_codegen("tests/go_tests/expression.yml", tmp_path)
    check_go(tmp_path, "tests/go_tests/expression_test.go")


def test_cwl_gen(tmp_path: Path) -> None:
    """End to end test of Go generator using the CWL schema."""
    go_codegen("tests/test_schema/CommonWorkflowLanguage.yml", tmp_path)
    documents = Path(str(get_data("tests/test_real_cwl")))
    shutil.copytree(documents, tmp_path, dirs_exist_ok=True)
    check_go(tmp_path, "tests/go_tests/cwl_test.go")


def test_error_messages_gen(tmp_path: Path) -> None:
    """End to end test of Go generator using invalid CWL documents."""
    go_codegen("tests/test_schema/CommonWorkflowLanguage.yml", tmp_path)
    shutil.copytree(str(get_data("tests/test_schema")), tmp_path, dirs_exist_ok=True)
    check_go(tmp_path, "tests/go_tests/errors_test.go")
