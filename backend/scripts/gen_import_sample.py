"""生成导入冒烟用的 Excel（组织结构 / 门店 / 门店人员 三个 Sheet）。

用法: python gen_import_sample.py <输出目录>
产出: import_ok.xlsx（正常数据）、import_bad.xlsx（关联断裂，用于核查报错）
"""
import sys
import os
from openpyxl import Workbook

DEPT_HEADERS = ["企业编码", "区域编码", "区域名称", "上级区域编码", "负责人", "状态"]
STORE_HEADERS = [
    "企业编码", "门店编码", "门店名称", "区域编码", "门店简称", "省", "市",
    "区县", "详细地址", "店长", "店长手机", "联系电话", "状态",
]
MEMBER_HEADERS = ["企业编码", "门店编码", "工号", "姓名", "手机号", "岗位固定编码", "所属区域编码", "状态"]


def build(path, depts, stores, members):
    wb = Workbook()
    ws = wb.active
    ws.title = "组织架构"
    ws.append(DEPT_HEADERS)
    for row in depts:
        ws.append(row)

    ws2 = wb.create_sheet("门店")
    ws2.append(STORE_HEADERS)
    for row in stores:
        ws2.append(row)

    ws3 = wb.create_sheet("门店人员")
    ws3.append(MEMBER_HEADERS)
    for row in members:
        ws3.append(row)

    wb.save(path)
    print(path, os.path.getsize(path))


def main():
    out = sys.argv[1] if len(sys.argv) > 1 else "."
    ok = os.path.join(out, "import_ok.xlsx")
    bad = os.path.join(out, "import_bad.xlsx")

    build(
        ok,
        depts=[
            ["DEMO", "BJ1", "北京大区", "", "张飞", "启用"],
            ["DEMO", "BJ101", "北京王府井区域", "BJ1", "张飞", "启用"],
        ],
        stores=[
            ["DEMO", "BJ001", "北京王府井店", "BJ101", "王府井", "北京", "北京", "东城区", "王府井大街 1 号", "诸葛亮", "13900000001", "010-88880000", "启用"],
        ],
        members=[
            ["DEMO", "BJ001", "BJ0001", "诸葛亮", "13900000001", "STORE_MANAGER", "BJ101", "启用"],
            ["DEMO", "BJ001", "BJ0002", "小兵", "13900000002", "", "BJ101", "启用"],
            ["DEMO", "", "BJ0003", "张飞", "13900000003", "AREA_MANAGER", "BJ1", "启用"],
        ],
    )

    build(
        bad,
        depts=[["DEMO", "BAD1", "断链测试大区", "", "", "启用"]],
        stores=[["DEMO", "BAD001", "断链测试门店", "NOPE", "断链", "北京", "北京", "东城区", "测试路 9 号", "", "", "", "启用"]],
        members=[["DEMO", "SH999", "BAD0001", "断链测试员", "13900000999", "", "BAD1", "启用"]],
    )


if __name__ == "__main__":
    main()
