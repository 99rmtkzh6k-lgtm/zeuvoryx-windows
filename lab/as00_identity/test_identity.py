import pathlib
import struct
import unittest
from lab.as00_identity import identity as p


class Identity(unittest.TestCase):
    def make_icons(self):
        data={(3,i+2,1033): bytes([i])* (i+1) for i in range(7)}
        group=struct.pack("<HHH",0,1,7)
        for i,n in enumerate([16,24,32,48,64,128,0]):
            group+=struct.pack("<BBBBHHIH",n,n,0,0,1,32,i+1,i+2)
        data[(14,1,1033)]=group
        return data

    def test_roundtrip_seven_exact_frames(self):
        data=self.make_icons()
        resources,frames,ico=p.icon_frames(data)
        self.assertEqual(resources,data)
        self.assertEqual(p.loose_ico_comparison(ico,frames),[True]*7)
        self.assertEqual(frames[-1]["width"],256)

    def test_modified_loose_icon_detected(self):
        _,frames,ico=p.icon_frames(self.make_icons())
        altered=ico[:-1]+bytes([ico[-1]^1])
        self.assertEqual(p.loose_ico_comparison(altered,frames),[True]*6+[False])

    def test_missing_frame(self):
        data=self.make_icons();del data[(3,8,1033)]
        with self.assertRaises(ValueError):p.icon_frames(data)

    def test_group_size_mismatch(self):
        data=self.make_icons();data[(3,8,1033)]=b"x"
        with self.assertRaises(ValueError):p.icon_frames(data)

    def test_missing_group(self):
        data=self.make_icons();del data[(14,1,1033)]
        with self.assertRaises(ValueError):p.icon_frames(data)

    def test_wrong_dimension(self):
        data=self.make_icons();group=bytearray(data[(14,1,1033)]);group[6]=20;data[(14,1,1033)]=bytes(group)
        with self.assertRaises(ValueError):p.icon_frames(data)

    def test_version_binary_fields(self):
        blob=p.version_blob("3.0.27")
        self.assertEqual(struct.unpack_from("<HHH",blob),(len(blob),52,0))
        fixed=struct.unpack_from("<13I",blob,40)
        self.assertEqual(fixed[:6],(0xFEEF04BD,0x10000,0x30000,0x1b0000,0x30000,0x1b0000))
        for key in ("CompanyName","Leonardo A Botelho","FileVersion","ProductVersion","3.0.27.0","040904B0","Translation"):
            self.assertIn((key+"\0").encode("utf-16le"),blob)

    def test_bad_version_range(self):
        with self.assertRaises(ValueError):p.version_blob("3.0.65536")

    def test_truncated_pe(self):
        for data in (b"",b"MZ",b"MZ"+bytes(64)):
            with self.subTest(data=data), self.assertRaises(ValueError):p.PE(data)

    def test_invalid_loose_ico_offset(self):
        _,frames,ico=p.icon_frames(self.make_icons())
        b=bytearray(ico);struct.pack_into("<I",b,18,0)
        with self.assertRaises(ValueError):p.loose_ico_comparison(b,frames)
