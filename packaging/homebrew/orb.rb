class Orb < Formula
  desc "One command for all your package managers"
  homepage "https://github.com/Hamuz-git/Orb"
  version "1.0"
  license "GPL-3.0-only"

  on_macos do
    on_arm do
      url "https://github.com/Hamuz-git/Orb/releases/download/v1.0/orb_darwin_arm64.tar.gz"
      sha256 "ec871ea722f203f05eb23f80992fb893f4ed7af0b299fc2bf826ed3aacad1922"
    end
    on_intel do
      url "https://github.com/Hamuz-git/Orb/releases/download/v1.0/orb_darwin_amd64.tar.gz"
      sha256 "50128d9c89d6cf2538892c6c9adae385e0023a0116f52faea53dd95a81d96911"
    end
  end

  on_linux do
    on_arm do
      url "https://github.com/Hamuz-git/Orb/releases/download/v1.0/orb_linux_arm64.tar.gz"
      sha256 "0d8c8faa3b518bb92558032133f7e69f0792afebcd02856c96450de339801a38"
    end
    on_intel do
      url "https://github.com/Hamuz-git/Orb/releases/download/v1.0/orb_linux_amd64.tar.gz"
      sha256 "a531f33569974149b14caee701802c77bc17ff5e61b91b742b588809e08e8913"
    end
  end

  depends_on "glow" => :recommended

  def install
    bin.install "orb"
  end

  test do
    assert_match "One command for all your package managers", shell_output("#{bin}/orb help")
  end
end
