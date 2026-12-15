import importlib.util
import sys
import tempfile
import unittest
from pathlib import Path
from unittest import mock

SCRIPT = Path(__file__).with_name('generate-standard-feature-describes.py')
spec = importlib.util.spec_from_file_location('feature_describes', SCRIPT)
generator = importlib.util.module_from_spec(spec)
spec.loader.exec_module(generator)

class FeatureDescribeGeneratorTest(unittest.TestCase):
    def test_check_detects_drift_without_writing(self):
        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory) / 'sidecar.gz'
            output.write_bytes(b'drift')
            with mock.patch.object(generator, 'OUTPUT', output), mock.patch.object(sys, 'argv', [str(SCRIPT), '--check']):
                with self.assertRaises(SystemExit) as error:
                    generator.main()
                self.assertNotEqual(error.exception.code, 0)
            self.assertEqual(output.read_bytes(), b'drift')

    def test_check_detects_catalog_field_drift_without_writing(self):
        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory) / 'catalog-fields.gz'
            output.write_bytes(b'drift')
            with mock.patch.object(generator, 'CATALOG_FIELDS_OUTPUT', output), mock.patch.object(sys, 'argv', [str(SCRIPT), '--check']):
                with self.assertRaises(SystemExit) as error:
                    generator.main()
                self.assertNotEqual(error.exception.code, 0)
            self.assertEqual(output.read_bytes(), b'drift')

    def test_rest_discovery_is_separate_from_startup(self):
        import gzip
        import json
        with gzip.open(generator.OUTPUT, 'rt') as handle:
            self.assertFalse('restCatalogs' in json.load(handle))
        with gzip.open(generator.REST_CATALOGS_OUTPUT, 'rt') as handle:
            self.assertEqual(json.load(handle), generator.rest_discovery_catalogs())

    def test_rest_only_captures_do_not_supply_apex_versions(self):
        import csv
        import gzip
        import json
        with gzip.open(generator.OUTPUT, 'rt') as handle:
            versions = json.load(handle)['fieldVersions']
        for obj in ('Knowledge__kav', 'KnowledgeArticleVersion', 'KnowledgeArticle'):
            self.assertNotIn(obj, versions)
        fixture = generator.ROOT / 'internal/storage/testdata/standard_feature_fields/feature_fields.tsv'
        with fixture.open() as handle:
            for row in csv.DictReader(handle, delimiter='\t'):
                self.assertNotIn(row['field'], versions.get(row['object'], {}),
                                 f"REST-only field promoted to Apex: {row['object']}.{row['field']}")

    def test_rest_only_captures_supply_rest_versions(self):
        import csv
        import gzip
        import json
        with gzip.open(generator.OUTPUT, 'rt') as handle:
            versions = json.load(handle)['restFieldVersions']
        self.assertFalse(versions['Knowledge__kav']['NextReviewDate']['57.0'])
        self.assertTrue(versions['Knowledge__kav']['NextReviewDate']['58.0'])
        fixture = generator.ROOT / 'internal/storage/testdata/standard_feature_fields/feature_fields.tsv'
        with fixture.open() as handle:
            for row in csv.DictReader(handle, delimiter='\t'):
                for api, bit in zip(range(50, 69), row['versions']):
                    self.assertEqual(versions[row['object']][row['field']][f'{api}.0'], bit == '1')


if __name__ == '__main__':
    unittest.main()
