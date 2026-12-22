from .state import Cai
# zhi cai type (overlap with turn reason)
SHANG_CAI = "赏采"
FA_CAI = "罚采"
SAN_CAI = "散采"
SHOU_ZHEN_BENCAI = "首真本采"
ZHEN_BENCAI = "真本采"
BANG_BENCAI = "傍本采"
TA_ZHEN_BENCAI = "ta真本采"
TA_BANG_BENCAI = "ta傍本采"
ZHEN_ZHUANG = "真撞"
BANG_ZHUANG = "傍撞"
HH_GUI_CAI = "混花贵采"

# turn reason
OVERLAP_PIECES = "己棋相叠"
ATTACK_PIECES = "成功打马"

#action type
PLACE_HORSE = "下马"
WALK_HORSE = "行马"

# cai type
CAI_MAP: dict[tuple[int, int, int], Cai] = {
    (6, 6, 6): Cai(type="赏采", name="碧油", caishu=18, n=6),
    (5, 5, 5): Cai(type="赏采", name="桃花重五", caishu=15, n=5),
    (4, 4, 4): Cai(type="赏采", name="堂印", caishu=12, n=8),
    (3, 3, 3): Cai(type="赏采", name="雁行儿", caishu=9, n=4),
    (2, 2, 2): Cai(type="赏采", name="拍板儿", caishu=6, n=4),
    (1, 1, 1): Cai(type="赏采", name="满盆星", caishu=3, n=4),
    (5, 6, 6): Cai(type="赏采", name="黑十七", caishu=17, n=2),
    (4, 5, 6): Cai(type="赏采", name="马军", caishu=15, n=2),
    (2, 3, 6): Cai(type="赏采", name="靴楦", caishu=11, n=2),
    (1, 4, 5): Cai(type="赏采", name="银十", caishu=10, n=2),
    (1, 3, 6): Cai(type="赏采", name="撮十", caishu=10, n=2),
    (1, 2, 3): Cai(type="罚采", name="小浮图", caishu=5),
    (1, 1, 2): Cai(type="罚采", name="小娘子", caishu=4),
    (4, 6, 6): Cai(type="散采", name="赤牛", caishu=16),
    (5, 5, 6): Cai(type="散采", name="黑牛", caishu=16),
    (3, 6, 6): Cai(type="散采", name="驴嘴", caishu=15),
    (3, 5, 6): Cai(type="散采", name="角搜", caishu=14),
    (4, 4, 6): Cai(type="散采", name="大开门", caishu=14),
    (4, 5, 5): Cai(type="散采", name="正台", caishu=14),
    (2, 6, 6): Cai(type="散采", name="筚篥", caishu=14),
    (2, 5, 6): Cai(type="散采", name="暮宿", caishu=13),
    (1, 6, 6): Cai(type="散采", name="大枪", caishu=13),
    (3, 5, 5): Cai(type="散采", name="皂鹤", caishu=13),
    (3, 4, 6): Cai(type="散采", name="野鸡顶", caishu=13),
    (4, 4, 5): Cai(type="散采", name="八五", caishu=13),
    (3, 4, 5): Cai(type="散采", name="花羔", caishu=12),
    (2, 5, 5): Cai(type="散采", name="丫角儿", caishu=12),
    (3, 3, 6): Cai(type="散采", name="条巾", caishu=12),
    (2, 4, 6): Cai(type="散采", name="赤十二", caishu=12),
    (1, 5, 6): Cai(type="散采", name="腰曲缕", caishu=12),
    (3, 3, 5): Cai(type="散采", name="䬣", caishu=11),
    (3, 4, 4): Cai(type="散采", name="红鹤", caishu=11),
    (2, 4, 5): Cai(type="散采", name="九二", caishu=11),
    (1, 5, 5): Cai(type="散采", name="小枪", caishu=11),
    (1, 4, 6): Cai(type="散采", name="急火钻", caishu=11),
    (2, 3, 5): Cai(type="散采", name="胡十", caishu=10),
    (3, 3, 4): Cai(type="散采", name="蛾眉", caishu=10),
    (2, 2, 6): Cai(type="散采", name="夹十", caishu=10),
    (2, 4, 4): Cai(type="散采", name="平头", caishu=10),
    (1, 3, 5): Cai(type="散采", name="撮九", caishu=9),
    (1, 2, 6): Cai(type="散采", name="拐九", caishu=9),
    (2, 3, 4): Cai(type="散采", name="妹九", caishu=9),
    (2, 2, 5): Cai(type="散采", name="夹九", caishu=9),
    (1, 4, 4): Cai(type="散采", name="丁九", caishu=9),
    (2, 3, 3): Cai(type="散采", name="雁八", caishu=8),
    (1, 3, 4): Cai(type="散采", name="撮八", caishu=8),
    (1, 2, 5): Cai(type="散采", name="拐八", caishu=8),
    (1, 1, 6): Cai(type="散采", name="大肚", caishu=8),
    (2, 2, 4): Cai(type="散采", name="夹八", caishu=8),
    (1, 1, 5): Cai(type="散采", name="白七", caishu=7),
    (1, 3, 3): Cai(type="散采", name="川七", caishu=7),
    (2, 2, 3): Cai(type="散采", name="夹七", caishu=7),
    (1, 2, 4): Cai(type="散采", name="拐七", caishu=7),
    (1, 1, 4): Cai(type="散采", name="火筒儿", caishu=6),
    (1, 2, 2): Cai(type="散采", name="小嘴", caishu=5),
    (1, 1, 3): Cai(type="散采", name="葫芦头", caishu=5)
}

CAISHU_MAP = dict[int, list[tuple[int, int, int]]] = {
    3: [(1, 1, 1)],
    4: [(1, 1, 2)],
    5: [(1, 2, 3), (1, 2, 2), (1, 1, 3)],
    6: [(2, 2, 2), (1, 1, 4)],
    7: [(1, 1, 5), (1, 3, 3), (2, 2, 3), (1, 2, 4)],
    8: [(2, 3, 3), (1, 3, 4), (1, 2, 5), (1, 1, 6), (2, 2, 4)],
    9: [(3, 3, 3), (1, 3, 5), (1, 2, 6), (2, 3, 4), (2, 2, 5), (1, 4, 4)],
    10: [(1, 4, 5), (1, 3, 6), (2, 3, 5), (3, 3, 4), (2, 2, 6), (2, 4, 4)],
    11: [(2, 3, 6), (3, 3, 5), (3, 4, 4), (2, 4, 5), (1, 5, 5), (1, 4, 6)],
    12: [(4, 4, 4), (3, 4, 5), (2, 5, 5), (3, 3, 6), (2, 4, 6), (1, 5, 6)],
    13: [(2, 5, 6), (1, 6, 6), (3, 5, 5), (3, 4, 6), (4, 4, 5)],
    14: [(3, 5, 6), (4, 4, 6), (4, 5, 5), (2, 6, 6)],
    15: [(5, 5, 5), (4, 5, 6), (3, 6, 6)],
    16: [(4, 6, 6), (5, 5, 6)],
    17: [(5, 6, 6)],
    18: [(6, 6, 6)]
}

GUI_CAI = [(6, 6, 6), (5, 5, 5), (4, 4, 4), (2, 2, 2), (1, 1, 1)]
JIA_CAI_MAP: dict[tuple[int, int, int], int] = {
    [2, 2, 6]: 6,
    [2, 2, 5]: 5,
    [2, 2, 4]: 4,
    [2, 2, 3]: 3,
}