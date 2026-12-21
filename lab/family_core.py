# lab/family_core.py - ZEUVORYX 3.0.24 LAB - Controle familiar independente
# Extraído de prepare_games314.py - só controle familiar legítimo. Sem jogos.

family_gate_enabled = False
allowed_profiles = []

def set_family_gate(enabled: bool):
    global family_gate_enabled
    family_gate_enabled = enabled
    return f"Controle familiar: {'ativado' if enabled else 'desativado'}"

def is_allowed(profile: str):
    if not family_gate_enabled:
        return True
    return profile in allowed_profiles

def add_profile(profile: str):
    if profile not in allowed_profiles:
        allowed_profiles.append(profile)
    return allowed_profiles

def remove_profile(profile: str):
    if profile in allowed_profiles:
        allowed_profiles.remove(profile)
    return allowed_profiles

def get_status():
    return {"enabled": family_gate_enabled, "profiles": allowed_profiles}
