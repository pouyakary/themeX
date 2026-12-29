class Themex < Formula
  desc "Universal definition for editor and desktop color themes"
  homepage "https://github.com/KhashayarDanesh/themeX"
  license "Apache-2.0"
  # There are no tagged releases yet, so this installs with --HEAD only.
  head "https://github.com/KhashayarDanesh/themeX.git", branch: "return-of-adapters"

  depends_on "go" => :build

  def install
    system "make", "install", "PREFIX=#{prefix}", "VERSION=#{version}"
  end

  test do
    assert_match version.to_s, shell_output("#{bin}/themex --version")

    (testpath/"sample.themex/theme.yml").write <<~YAML
      version: 1.0.0
      author: Homebrew
      description: Sample theme
      themes:
        - name: Sample Dark
          uuid: 00000000-0000-0000-0000-000000000001
          baseColor: dark
          style: dark
          colors:
            comment: 6A9955
          settings:
            background: "#1e1e1e"
            foreground: "#d4d4d4"
            caret: "#ffffff"
            invisibles: "#404040"
            lineHighlight: "#2a2a2a"
            selection: "#264f78"
            comment: ".comment"
      rules:
        - name: Comments
          scope: comment
          color: ".comment"
    YAML
    system bin/"themex", "sample.themex"
    assert_path_exists testpath/"builds/obsidian"
  end
end
