class Orb < Formula
  desc "One command for all your package managers"
  homepage "https://github.com/Hamuz-git/Orb"
  version "1.0.0"
  license "GPL-3.0-only"
  depends_on "glow" => :recommended

  on_macos do
    on_arm do
      url "https://github.com/Hamuz-git/Orb/releases/download/v1.0.0/orb_darwin_arm64.tar.gz"
      sha256 "REPLACE_WITH_THE_SHA256_OF_THIS_FILE"
    end
    on_intel do
      url "https://github.com/Hamuz-git/Orb/releases/download/v1.0.0/orb_darwin_amd64.tar.gz"
      sha256 "REPLACE_WITH_THE_SHA256_OF_THIS_FILE"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/Hamuz-git/Orb/releases/download/v1.0.0/orb_linux_arm64.tar.gz"
      sha256 "REPLACE_WITH_THE_SHA256_OF_THIS_FILE"
    end
    on_intel do
      url "https://github.com/Hamuz-git/Orb/releases/download/v1.0.0/orb_linux_amd64.tar.gz"
      sha256 "REPLACE_WITH_THE_SHA256_OF_THIS_FILE"
    end
  end

  def install
    bin.install "orb"
  end

  test do
    assert_match "One command for all your package managers", shell_output("#{bin}/orb help")
  end
end
