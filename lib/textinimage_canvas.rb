module TextinimageCanvas
  HOMEPAGE_URL = "https://textinimage.com/"

  PRESETS = [
    { id: "caption-top-strip", ratio_or_scale: "4:5", description: "add white header strip above photo with centered bold sans-serif caption" },
    { id: "speech-bubble", ratio_or_scale: "1:1", description: "rounded comic dialogue bubble with dynamic tail anchor toward subject" },
    { id: "dseg7-datestamp", ratio_or_scale: "3:2", description: "retro 90s digital camera orange 7-segment date stamp in bottom-right safe zone" },
    { id: "circle-badge", ratio_or_scale: "1:1", description: "polar arc glyph placement around outer radius with balanced kerning" },
    { id: "quote-overlay", ratio_or_scale: "4:5", description: "high-contrast quote typography with round-join outline and soft drop shadow" }
  ].freeze

  def self.list_presets
    PRESETS.map(&:dup)
  end

  def self.get_preset(id)
    key = id.to_s.strip.downcase
    PRESETS.find { |p| p[:id] == key }
  end

  def self.build_workflow_url(path = "")
    clean = path.to_s.strip.sub(%r{\A/+}, "")
    return HOMEPAGE_URL if clean.empty?
    "#{HOMEPAGE_URL.sub(%r{/+$}, '')}/#{clean}"
  end
end
