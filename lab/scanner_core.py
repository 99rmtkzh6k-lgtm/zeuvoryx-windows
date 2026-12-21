# lab/scanner_core.py - ZEUVORYX 3.0.24 LAB - Núcleo independente do scanner
# Extraído de lab/prepare_build48.py - só scanner, progresso e cancelamento. Sem jogos.

scanner_done = False
scanner_running = False
scanner_cancel_requested = False
files_scanned = 0
bytes_scanned = 0

def start_scan():
    global scanner_done, scanner_running, scanner_cancel_requested, files_scanned, bytes_scanned
    scanner_done = False
    scanner_running = True
    scanner_cancel_requested = False
    files_scanned = 0
    bytes_scanned = 0

def update_progress(files, bytes_total):
    global files_scanned, bytes_scanned
    if scanner_done or scanner_cancel_requested:
        return
    files_scanned = files
    bytes_scanned = bytes_total
    # Atualização a cada 500ms - chamada pelo loop principal
    chart(files, scanner_running and not scanner_done)
    measureSpeed(bytes_total, scanner_running and not scanner_done)

def request_cancel():
    global scanner_cancel_requested
    scanner_cancel_requested = True
    return "Cancelando varredura..."

def finish_scan():
    global scanner_done, scanner_running
    scanner_done = True
    scanner_running = False
    stop_charts()
    stop_counters()
    release_resources()
    return "Concluído"

def on_engine_stopped():
    global scanner_running
    scanner_running = False
    if scanner_cancel_requested:
        return "Varredura cancelada pelo usuário."
    if scanner_done:
        return "Motor parado. Varredura concluída."
    return "Motor parado."

def chart(files, running):
    pass # Mantém compatibilidade com interface atual - não recria gráfico de jogo

def measureSpeed(bytes_total, running):
    pass # Mantém compatibilidade com medidor atual

def stop_charts():
    pass

def stop_counters():
    pass

def release_resources():
    pass
