#!/usr/bin/env python3
# Сборка финального отчёта: объединение основного отчёта и Приложения А,
# сокращение объёма до ~20 страниц, вставка скриншотов вместо плейсхолдеров,
# нумерация страниц с 4.
import copy
from pathlib import Path

from docx import Document
from docx.shared import Cm, Pt
from docx.enum.text import WD_ALIGN_PARAGRAPH
from docx.oxml.ns import qn, nsmap
from docx.oxml import OxmlElement

ROOT = Path(__file__).resolve().parent.parent
SRC_MAIN = ROOT / "docs" / "main-otchet" / "Otchet_Preddiplomnaya_Andiev.docx"
SRC_APP  = ROOT / "docs" / "main-otchet" / "Otchet_Preddiplomnaya_Andiev_Prilozhenie_A.docx"
SCREEN   = ROOT / "deliverables" / "screenshots"
DST      = ROOT / "deliverables" / "Otchet_Final_Andiev.docx"

# Скриншоты, которые остаются. Остальные плейсхолдеры удаляются вместе
# с подписями рисунков и связанными абзацами.
PLACEHOLDER_TO_IMAGE = {
    "Рисунок 2.6.1: 01-login.png":         "01-login.png",
    "Рисунок 2.6.3: 06-clients-list.png":  "06-clients-list.png",
}

# Подписи рисунков, которые остаются (переименовываются в сквозную нумерацию).
KEEP_CAPTIONS = {
    "Рисунок 2.6.1 — Экран авторизации":      "Рисунок 1 — Экран авторизации",
    "Рисунок 2.6.3 — Список VLESS-клиентов":  "Рисунок 2 — Список VLESS-клиентов",
}

# Параграфы, начало текста которых означает «удалить весь раздел до
# следующего заголовка из STOP_HEADINGS».
DROP_SECTIONS = [
    "2.2 Модель данных и миграции",
    "2.5 Журнал событий безопасности",
]
STOP_HEADINGS = (
    "2.1 ", "2.2 ", "2.3 ", "2.4 ", "2.5 ", "2.6 ", "2.7 ",
    "ЗАКЛЮЧЕНИЕ", "ЛИТЕРАТУРА",
)

# Подписи таблиц (по началу) — удалить (вместе с самой таблицей,
# идущей следом).
DROP_TABLE_CAPTIONS = [
    "Таблица 2.3.1 — Перечень эндпоинтов",
    "Таблица 2.5.1 — Типы событий",
    "Таблица 2.7.2 — Распределение событий",
]

# Первые ячейки таблиц-листингов в основном отчёте (которые нужно
# удалить — кодовые блоки делают отчёт большим, а ключевые листинги
# остаются в Приложении А).
DROP_CODE_BLOCKS_BY_FIRST_LINE = (
    "-- +goose Up",
    'auth.Post("/users",',
    "// config.json — bind-mounted",
)

# Параграфы, начинающиеся с этих строк, удаляются индивидуально
# (используется для сокращения длинных раcсуждений в 2.4/2.6/2.7/
# Заключении и Литературе).
DROP_PARAGRAPHS_STARTING = (
    # 2.1 — углубление в архитектуру
    "Выбор конкретных технологий продиктован задачами стенда",
    "Взаимодействие компонентов проиллюстрировано сценарием",
    # 2.3 — детали API/RBAC
    "Программный интерфейс REST API публикуется",
    "Технически проверка ролей вынесена в отдельный middleware",
    "При необходимости расширить или ограничить набор ролей",
    "Доступ к базе данных построен на связке sqlc и pgx",
    # 2.4 — углублённые инженерные подробности
    "Ряд инженерных решений на стыке ConfigManager",
    "Атомарность записи относительно конкурентных",
    "Второе инженерное решение касается канала перезапуска",
    "Конфигурация подключения, передаваемая конечному пользователю",
    "Управление XRay со стороны серверного модуля сосредоточено",
    # 2.6 — детали реализации UI
    "Компоненты Vue написаны в стиле Composition API",
    "Исходный код фронтенда сосредоточен в каталоге frontend",
    "Аутентификация на стороне клиента построена на хранении JWT",
    "Маршрутизация выполнена средствами vue-router",
    "Приложение содержит девять страниц",
    "Дополнительные снимки экранов, иллюстрирующие диалоги",
    # 2.7 — детали скриптов тестирования
    "Набор сценариев оформлен в виде четырёх bash-скриптов",
    "Сквозной сценарий e2e-final.sh структурирован в семь шагов",
    "Четвёртый шаг отрабатывает жизненный цикл заявки",
    "По итогам прогона зафиксирована полная синхронизация",
    "В ходе тестирования и анализа архитектуры выявлен ряд ограничений",
    "Перечисленные ограничения не препятствуют демонстрации",
    # Заключение — длинные перечисления навыков
    "По серверной разработке: реализация HTTP-API",
    "По безопасности: выпуск и проверка JWT",
    "По специализированной части: конфигурирование XRay",
    "Помимо практических навыков, в работе над прототипом",
    "Подход OWASP Password Storage Cheat Sheet редакции",
    "Модель управления доступом RBAC реализована",
    # Литература — оставляем первые шесть пунктов
    "7. Temoshok",
    "8. Project X. Xray-core",
    "9. Project X. VLESS Protocol",
    "10. OWASP Foundation. Logging Cheat Sheet",
    "11. Vue.js. The Progressive JavaScript Framework",
    "12. Souppaya M., Scarfone K.",
    "В ходе практики использованы программные средства",
)


def is_paragraph(el):
    return el.tag == qn("w:p")


def is_table(el):
    return el.tag == qn("w:tbl")


def para_text(el):
    return "".join(t.text or "" for t in el.iter(qn("w:t")))


def first_cell_text(tbl_el):
    cell = tbl_el.find(qn("w:tr") + "/" + qn("w:tc"))
    if cell is None:
        return ""
    return "".join(t.text or "" for t in cell.iter(qn("w:t")))


def clear_paragraph(p_el):
    """Удаляет все runs (w:r) из параграфа, оставляя w:pPr."""
    for child in list(p_el):
        if child.tag != qn("w:pPr"):
            p_el.remove(child)


def set_paragraph_text(p_el, text):
    """Полностью переписывает текст параграфа (с сохранением pPr)."""
    clear_paragraph(p_el)
    r = OxmlElement("w:r")
    rpr = OxmlElement("w:rPr")
    rfonts = OxmlElement("w:rFonts")
    rfonts.set(qn("w:ascii"), "Times New Roman")
    rfonts.set(qn("w:hAnsi"), "Times New Roman")
    rfonts.set(qn("w:cs"), "Times New Roman")
    sz = OxmlElement("w:sz"); sz.set(qn("w:val"), "28")  # 14 pt
    rpr.append(rfonts); rpr.append(sz)
    r.append(rpr)
    t = OxmlElement("w:t"); t.text = text
    t.set(qn("xml:space"), "preserve")
    r.append(t)
    p_el.append(r)


def cell_to_image(table, image_path, caption=None, width_cm=15.5):
    """Подменяет первую (и единственную) ячейку 1×1-плейсхолдера на
    встроенное изображение. Подпись «Рисунок N — ...» добавляется
    отдельным параграфом ниже автоматически (через keep_captions)."""
    cell = table.cell(0, 0)
    # очистить все параграфы внутри ячейки
    for p in list(cell.paragraphs):
        p._element.getparent().remove(p._element)
    p = cell.add_paragraph()
    p.alignment = WD_ALIGN_PARAGRAPH.CENTER
    run = p.add_run()
    run.add_picture(str(image_path), width=Cm(width_cm))


def configure_page_numbering(doc, start_at=4):
    """Включает нумерацию страниц по центру нижнего колонтитула TNR 14,
    начинать с номера start_at. Запись делается в footer первой секции."""
    section = doc.sections[0]
    sectPr = section._sectPr

    # 1. Установить начальный номер страницы.
    pgNumType = sectPr.find(qn("w:pgNumType"))
    if pgNumType is None:
        pgNumType = OxmlElement("w:pgNumType")
        sectPr.append(pgNumType)
    pgNumType.set(qn("w:start"), str(start_at))

    # 2. Footer: один параграф по центру с полем PAGE.
    footer = section.footer
    # Удалить существующее содержимое (если есть).
    for p in list(footer.paragraphs):
        p._element.getparent().remove(p._element)
    p = footer.add_paragraph()
    p.alignment = WD_ALIGN_PARAGRAPH.CENTER

    # build run with PAGE field
    r = OxmlElement("w:r")
    rpr = OxmlElement("w:rPr")
    rfonts = OxmlElement("w:rFonts")
    rfonts.set(qn("w:ascii"), "Times New Roman")
    rfonts.set(qn("w:hAnsi"), "Times New Roman")
    rfonts.set(qn("w:cs"), "Times New Roman")
    sz = OxmlElement("w:sz"); sz.set(qn("w:val"), "28")
    rpr.append(rfonts); rpr.append(sz)
    r.append(rpr)
    fldChar1 = OxmlElement("w:fldChar"); fldChar1.set(qn("w:fldCharType"), "begin")
    instr = OxmlElement("w:instrText"); instr.text = " PAGE   \\* MERGEFORMAT "
    instr.set(qn("xml:space"), "preserve")
    fldChar2 = OxmlElement("w:fldChar"); fldChar2.set(qn("w:fldCharType"), "end")
    r.append(fldChar1); r.append(instr); r.append(fldChar2)
    p._element.append(r)


def remove_listing_appendix_a_tail(doc):
    """В основном отчёте после ЛИТЕРАТУРЫ может оказаться остаток
    Прил. А, который вернёт объём к 40 стр. Эта функция ничего не делает
    в текущем основном отчёте, оставлена для симметрии."""
    pass


def add_appendix_a_from(doc, appendix_doc):
    """Дописывает в основной документ компактный заголовок Прил. А +
    одна таблица А.1 (перечень листингов) + один ключевой листинг
    (Auditor.Log — самый короткий). Полные листинги остаются в
    отдельном файле Прил. А, сдаваемом вместе с основным отчётом."""
    body = doc.element.body
    sectPr = body.find(qn("w:sectPr"))

    def ins(el):
        body.insert(list(body).index(sectPr), el)

    # 1. Заголовок
    p = OxmlElement("w:p")
    pPr = OxmlElement("w:pPr")
    pageBreakBefore = OxmlElement("w:pageBreakBefore"); pPr.append(pageBreakBefore)
    jc = OxmlElement("w:jc"); jc.set(qn("w:val"), "center"); pPr.append(jc)
    p.append(pPr)
    r = OxmlElement("w:r")
    rpr = OxmlElement("w:rPr")
    rfonts = OxmlElement("w:rFonts")
    rfonts.set(qn("w:ascii"), "Times New Roman"); rfonts.set(qn("w:hAnsi"), "Times New Roman")
    b = OxmlElement("w:b")
    sz = OxmlElement("w:sz"); sz.set(qn("w:val"), "30")
    rpr.append(rfonts); rpr.append(b); rpr.append(sz)
    r.append(rpr)
    t = OxmlElement("w:t"); t.text = "ПРИЛОЖЕНИЕ А. ЛИСТИНГИ ПРОГРАММНЫХ МОДУЛЕЙ"
    r.append(t); p.append(r)
    ins(p)

    # 2. Пояснительный абзац (компактный)
    p = OxmlElement("w:p")
    pPr = OxmlElement("w:pPr")
    ind = OxmlElement("w:ind"); ind.set(qn("w:firstLine"), "709"); pPr.append(ind)
    p.append(pPr)
    r = OxmlElement("w:r")
    rpr = OxmlElement("w:rPr")
    rfonts = OxmlElement("w:rFonts")
    rfonts.set(qn("w:ascii"), "Times New Roman"); rfonts.set(qn("w:hAnsi"), "Times New Roman")
    sz = OxmlElement("w:sz"); sz.set(qn("w:val"), "28")
    rpr.append(rfonts); rpr.append(sz)
    r.append(rpr)
    t = OxmlElement("w:t")
    t.text = ("Перечень из десяти листингов программных модулей прототипа сведён "
              "в таблицу А.1. Сами листинги в полном виде содержатся в отдельном "
              "файле Otchet_Preddiplomnaya_Andiev_Prilozhenie_A.docx, сдаваемом "
              "вместе с настоящим отчётом.")
    t.set(qn("xml:space"), "preserve")
    r.append(t); p.append(r)
    ins(p)

    # 3. Из Приложения А копируем: «Таблица А.1» подпись + первая таблица
    #    + «Листинг А.10» (заголовок + исходный файл + таблица с кодом).
    app_body = appendix_doc.element.body
    elems = list(app_body.iterchildren())

    keep_seq = []
    # таблица А.1
    for i, el in enumerate(elems):
        if is_paragraph(el) and para_text(el).strip().startswith("Таблица А.1"):
            keep_seq.append(i)
            # следующая таблица
            for j in range(i + 1, len(elems)):
                if is_table(elems[j]):
                    keep_seq.append(j); break
                if is_paragraph(elems[j]) and para_text(elems[j]).strip():
                    break
            break

    # листинг А.10 — НЕ копируем в основной файл, чтобы влезть в 20 листов;
    # полный листинг остаётся в Otchet_Preddiplomnaya_Andiev_Prilozhenie_A.docx.

    for idx in keep_seq:
        ins(copy.deepcopy(elems[idx]))


def main():
    doc = Document(SRC_MAIN)
    body = doc.element.body

    # 1. Помечаем элементы на удаление.
    elems = list(body.iterchildren())
    to_remove = set()

    # 1a. Удаление целых разделов по DROP_SECTIONS.
    dropping = False
    for i, el in enumerate(elems):
        if not is_paragraph(el):
            if dropping:
                to_remove.add(i)
            continue
        txt = para_text(el).strip()
        if any(txt.startswith(s) for s in DROP_SECTIONS):
            dropping = True
            to_remove.add(i)
            continue
        if dropping and any(txt.startswith(h) for h in STOP_HEADINGS) and not any(txt.startswith(s) for s in DROP_SECTIONS):
            dropping = False
        if dropping:
            to_remove.add(i)

    # 1b. Удаление таблиц с подписями из DROP_TABLE_CAPTIONS.
    for i, el in enumerate(elems):
        if not is_paragraph(el):
            continue
        txt = para_text(el).strip()
        if any(txt.startswith(c) for c in DROP_TABLE_CAPTIONS):
            to_remove.add(i)
            # следующая таблица
            for j in range(i + 1, len(elems)):
                if is_table(elems[j]):
                    to_remove.add(j)
                    break
                if is_paragraph(elems[j]) and para_text(elems[j]).strip():
                    break

    # 1c. Удаление code-block таблиц.
    for i, el in enumerate(elems):
        if is_table(el):
            first = first_cell_text(el)
            if any(first.startswith(s) for s in DROP_CODE_BLOCKS_BY_FIRST_LINE):
                to_remove.add(i)

    # 1c.bis Удаление отдельных абзацев по началу текста.
    for i, el in enumerate(elems):
        if is_paragraph(el):
            txt = para_text(el).strip()
            if any(txt.startswith(s) for s in DROP_PARAGRAPHS_STARTING):
                to_remove.add(i)

    # 1d. Удаление плейсхолдеров и подписей рисунков, кроме KEEP.
    for i, el in enumerate(elems):
        if is_table(el):
            first = first_cell_text(el)
            if first.startswith("[ЗДЕСЬ ВСТАВИТЬ ИЗОБРАЖЕНИЕ"):
                key = next((k for k in PLACEHOLDER_TO_IMAGE if k in first), None)
                if key is None:
                    to_remove.add(i)
        if is_paragraph(el):
            txt = para_text(el).strip()
            if txt.startswith("Рисунок 2.") and " — " in txt:
                if not any(txt.startswith(k) for k in KEEP_CAPTIONS):
                    to_remove.add(i)

    # 2. Удаление помеченных элементов.
    for idx in sorted(to_remove, reverse=True):
        body.remove(elems[idx])

    # 3. Замена оставшихся плейсхолдеров на картинки + переименование подписей.
    # После удалений индексы таблиц/параграфов изменились — обходим заново.
    for tbl in doc.tables:
        first = first_cell_text(tbl._element)
        if not first.startswith("[ЗДЕСЬ ВСТАВИТЬ ИЗОБРАЖЕНИЕ"):
            continue
        key = next((k for k in PLACEHOLDER_TO_IMAGE if k in first), None)
        if key is None:
            continue
        img_name = PLACEHOLDER_TO_IMAGE[key]
        img_path = SCREEN / img_name
        if not img_path.exists():
            print(f"!!! не найден файл: {img_path}")
            continue
        cell_to_image(tbl, img_path)

    # 4. Переименовать оставшиеся подписи «Рисунок 2.x.y» → «Рисунок N».
    for p in doc.paragraphs:
        txt = p.text.strip()
        for old, new in KEEP_CAPTIONS.items():
            if txt.startswith(old):
                # сохраняем стиль параграфа, переписываем содержимое
                clear_paragraph(p._element)
                # центрируем
                pPr = p._element.find(qn("w:pPr"))
                if pPr is None:
                    pPr = OxmlElement("w:pPr"); p._element.insert(0, pPr)
                jc = pPr.find(qn("w:jc"))
                if jc is None:
                    jc = OxmlElement("w:jc"); pPr.append(jc)
                jc.set(qn("w:val"), "center")
                set_paragraph_text(p._element, new)
                break

    # 5. Дописываем краткий вариант Приложения А.
    app = Document(SRC_APP)
    add_appendix_a_from(doc, app)

    # 6. Нумерация страниц с 4 (PAGE field в footer).
    configure_page_numbering(doc, start_at=4)

    DST.parent.mkdir(parents=True, exist_ok=True)
    doc.save(DST)
    print(f"OK → {DST}")
    print(f"   параграфов: {len(doc.paragraphs)}, таблиц: {len(doc.tables)}")


if __name__ == "__main__":
    main()
