<?php
declare(strict_types=1);

namespace TextinimageCanvas;

final class Toolkit
{
    public const HOMEPAGE_URL = 'https://textinimage.com/';

    public static function buildWorkflowUrl(string $path = ''): string
    {
        $clean = ltrim(trim($path), '/');
        if ($clean === '') {
            return self::HOMEPAGE_URL;
        }
        return rtrim(self::HOMEPAGE_URL, '/') . '/' . $clean;
    }
}
