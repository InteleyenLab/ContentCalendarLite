from content_calendar.calendar import build_calendar

def test_builds_seven_content_entries():
    result = build_calendar("Acme", "LinkedIn", "educate")
    assert len(result) == 7
    assert result[0]["channel"] == "LinkedIn"
    assert "Acme" in result[0]["idea"]