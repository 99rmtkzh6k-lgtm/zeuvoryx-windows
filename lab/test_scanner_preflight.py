"""Unit tests for the preflight scope guard, not a Windows/application test."""
import ast
import sys
import unittest
from pathlib import Path
from prepare_build48 import patch_html
from prepare_scanner_preflight import check_scope, FORBIDDEN, REQUIRED

class ScannerPreflightTests(unittest.TestCase):
    def setUp(self):
        source = ast.parse(Path(__file__).with_name("prepare_build48.py").read_text(encoding="utf-8"))
        fn = next(x for x in source.body if isinstance(x,ast.FunctionDef) and x.name=="patch_html")
        anchors=[]
        for node in fn.body:
            if isinstance(node,ast.If) and isinstance(node.test,ast.UnaryOp):
                break
            if isinstance(node,ast.Assign) and isinstance(node.value,ast.Call) and isinstance(node.value.func,ast.Name) and node.value.func.id=="one":
                anchors.append(ast.literal_eval(node.value.args[1]))
        fixture="\n".join(anchors+[t for t in REQUIRED if t not in ("z48CancelAt","inventory_314?.scanner_done")])
        self.html=patch_html(fixture,include_games=False)
        self.native="package main"

    def test_shared_patch(self):
        check_scope(self.html,self.native)

    def test_excluded_markers(self):
        for token in FORBIDDEN:
            with self.subTest(token=token):
                with self.assertRaises(RuntimeError):
                    check_scope(self.html+token,self.native)
                with self.assertRaises(RuntimeError):
                    check_scope(self.html,self.native+token)

    def test_required_markers(self):
        for token in REQUIRED:
            with self.subTest(token=token):
                with self.assertRaises(RuntimeError):
                    check_scope(self.html.replace(token,""),self.native)

    def test_generated_arcade_file(self):
        with self.assertRaises(RuntimeError):
            check_scope(self.html,self.native,True)

if __name__=="__main__":
    unittest.main()
