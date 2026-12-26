import unittest
from types import SimpleNamespace as NS
from transcribe import convert

class ConvertTest(unittest.TestCase):
    def test_hindi(self):
        cues, words = convert([NS(start=0.2, end=1.5, text=" नमस्ते दुनिया ", words=[NS(start=0.2,end=0.7,word=" नमस्ते")])])
        self.assertEqual(cues["segments"][0]["text"], "नमस्ते दुनिया")
        self.assertEqual(words["words"][0]["start"], 0.2)
    def test_empty(self):
        self.assertEqual(convert([]), ({"segments": []}, {"words": []}))

if __name__ == "__main__":
    unittest.main()
