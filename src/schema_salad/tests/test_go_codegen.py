"""Test Go code generation."""

import shutil
import subprocess
from pathlib import Path

import pytest

from schema_salad.main import main

from .util import get_data

pytestmark = pytest.mark.skipif(shutil.which("go") is None, reason="Go is not installed")


def test_record_gen(tmp_path: Path) -> None:
    """End to end test of Go generator using a one record schema."""
    go_codegen("tests/go_tests/record.yml", tmp_path)
    run_go(tmp_path, "vet", "./...")


def go_codegen(schema: str, target: Path) -> None:
    """Help using the Go code generation function."""
    argv = ["--codegen", "go", "--codegen-package", "example.com/salad"]
    assert main(argv + ["--codegen-target", str(target), get_data(schema)]) == 0


def run_go(target: Path, *args: str) -> None:
    """Run the given Go command inside the generated module."""
    result = subprocess.run(["go", *args], cwd=target, capture_output=True, text=True)
    assert result.returncode == 0, result.stdout + result.stderr
